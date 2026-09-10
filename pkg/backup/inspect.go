package backup

import (
	"ads-systweak/pkg/execx"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var receiptName = regexp.MustCompile(`^(command-)?[a-f0-9]{64}\.json$`)

type Receipt struct {
	ID        string    `json:"id"`
	Revision  string    `json:"revision"`
	Kind      string    `json:"kind"`
	Domain    string    `json:"domain,omitempty"`
	Key       string    `json:"key,omitempty"`
	Scope     string    `json:"scope,omitempty"`
	TweakID   string    `json:"tweakID,omitempty"`
	Timestamp string    `json:"timestamp,omitempty"`
	Type      ValueType `json:"type,omitempty"`
	Exists    bool      `json:"exists"`
	Valid     bool      `json:"valid"`
	Problem   string    `json:"problem,omitempty"`
	Original  string    `json:"-"`
}

func Directory() (string, error) {
	s, err := defaultStore()
	if err != nil {
		return "", err
	}
	return s.Dir, nil
}
func DefaultsReceiptID(scope, domain, key string) string {
	s := Store{Scope: scope}
	return filepath.Base(s.path(domain, key))
}
func Inspect(dir string) ([]Receipt, error) {
	result := []Receipt{}
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("backup directory must be a real directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	if len(entries) > 4096 {
		return nil, errors.New("too many backup files to inspect")
	}
	totalBytes := int64(0)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		if info, err := entry.Info(); err == nil {
			totalBytes += info.Size()
			if totalBytes > 8*1024*1024 {
				return nil, errors.New("backup inventory exceeds 8 MiB; inspect fewer receipts at a time")
			}
		}
		r, err := ReadReceipt(dir, entry.Name())
		if err != nil {
			r = Receipt{ID: entry.Name(), Problem: err.Error()}
		}
		result = append(result, r)
	}
	return result, nil
}
func ReadReceipt(dir, id string) (Receipt, error) {
	r := Receipt{ID: id}
	directory, dirErr := os.Lstat(dir)
	if dirErr != nil {
		return r, dirErr
	}
	if !directory.IsDir() || directory.Mode()&os.ModeSymlink != 0 {
		return r, errors.New("backup directory must be a real directory")
	}
	if !receiptName.MatchString(id) {
		return r, errors.New("invalid receipt filename")
	}
	info, err := os.Lstat(filepath.Join(dir, id))
	if err != nil {
		return r, err
	}
	if !info.Mode().IsRegular() || info.Size() > 1024*1024 {
		return r, errors.New("receipt must be a regular file under 1 MiB")
	}
	f, err := os.Open(filepath.Join(dir, id))
	if err != nil {
		return r, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return r, err
	}
	if !os.SameFile(info, opened) {
		return r, errors.New("receipt changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(f, 1024*1024+1))
	if err != nil {
		return r, err
	}
	if len(data) > 1024*1024 {
		return r, errors.New("receipt too large")
	}
	r.Revision = fmt.Sprintf("%x", sha256.Sum256(data))
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(data, &fields); err != nil {
		return r, errors.New("invalid receipt JSON")
	}
	if strings.HasPrefix(id, "command-") {
		if len(fields["state"]) == 0 || fields["state"][0] != '"' {
			return r, errors.New("command receipt must contain a string state")
		}
		var e struct {
			ID        string `json:"id"`
			State     string `json:"state"`
			Timestamp string `json:"timestamp"`
		}
		if err = json.Unmarshal(data, &e); err != nil {
			return r, errors.New("invalid command receipt JSON")
		}
		if id != fmt.Sprintf("command-%x.json", sha256.Sum256([]byte(e.ID))) || e.ID == "" {
			return r, errors.New("command receipt identity mismatch")
		}
		r.Kind = "command"
		r.TweakID = e.ID
		r.Timestamp = e.Timestamp
		r.Original = e.State
		r.Exists = true
	} else {
		var e BackupEntry
		if v, ok := fields["value"]; ok && (len(v) == 0 || v[0] != '"') {
			return r, errors.New("preference receipt value must be a string")
		}
		if string(fields["exists"]) != "true" && string(fields["exists"]) != "false" {
			return r, errors.New("receipt must explicitly record whether the original existed")
		}
		if err = json.Unmarshal(data, &e); err != nil {
			return r, errors.New("invalid preference receipt JSON")
		}
		if e.Domain == "" || e.Key == "" || strings.ContainsAny(e.Domain+e.Key, "\x00") || len(e.Domain) > 512 || len(e.Key) > 512 {
			return r, errors.New("invalid preference identity")
		}
		if e.Scope != "" && e.Scope != "currentHost" {
			return r, errors.New("unsupported preference scope")
		}
		if id != DefaultsReceiptID(e.Scope, e.Domain, e.Key) {
			return r, errors.New("preference receipt identity mismatch")
		}
		if !e.Exists && (e.Value != "" || e.Type != "") {
			return r, errors.New("absent-value receipt contains a value or type")
		}
		if e.Exists {
			if err = validateValue(e.Type, e.Value); err != nil {
				return r, err
			}
		}
		r.Kind = "defaults"
		r.Domain = e.Domain
		r.Key = e.Key
		r.Scope = e.Scope
		r.Type = e.Type
		r.Timestamp = e.Timestamp
		r.Exists = e.Exists
		r.Original = e.Value
	}
	r.Valid = true
	return r, nil
}
func validateValue(kind ValueType, value string) error {
	if strings.ContainsRune(value, 0) {
		return errors.New("receipt value contains NUL")
	}
	switch kind {
	case TypeString:
		return nil
	case TypeBool:
		if value == "true" || value == "false" || value == "1" || value == "0" {
			return nil
		}
	case TypeInt:
		if _, err := strconv.ParseInt(value, 10, 64); err == nil {
			return nil
		}
	case TypeFloat:
		if v, err := strconv.ParseFloat(value, 64); err == nil && !math.IsInf(v, 0) && !math.IsNaN(v) {
			return nil
		}
	}
	return errors.New("invalid or unsupported receipt value type")
}
func RestoreReceipt(r Receipt) error {
	dir, err := Directory()
	if err != nil {
		return err
	}
	client := commandDefaultsClient{runner: execx.OSRunner{}, currentHost: r.Scope == "currentHost"}
	return restoreInspectedReceipt(dir, r, client)
}
func restoreInspectedReceipt(dir string, r Receipt, client DefaultsClient) error {
	current, err := ReadReceipt(dir, r.ID)
	if err != nil {
		return err
	}
	if current.Revision != r.Revision || current.Kind != "defaults" {
		return errors.New("receipt changed; preview again")
	}
	if current.Exists {
		err = client.Write(current.Domain, current.Key, current.Type, current.Original)
	} else {
		err = client.Delete(current.Domain, current.Key)
	}
	if err != nil {
		return err
	}
	after, err := ReadReceipt(dir, current.ID)
	if err != nil {
		return fmt.Errorf("setting restored but receipt could not be rechecked: %w", err)
	}
	if after.Revision != current.Revision {
		return errors.New("setting restored but receipt changed; receipt was retained")
	}
	if err = os.Remove(filepath.Join(dir, current.ID)); err != nil {
		return fmt.Errorf("setting restored but receipt could not be consumed: %w", err)
	}
	return nil
}
