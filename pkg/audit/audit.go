// Package audit stores bounded activity metadata, never command arguments, output,
// preference values, filesystem paths, or free-form errors.
package audit

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"sync/atomic"
	"time"
)

var enabled atomic.Bool
var mu sync.Mutex
var referencePattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

func Enable()       { enabled.Store(true) }
func Enabled() bool { return enabled.Load() }

type Event struct {
	Time      string `json:"time"`
	Operation string `json:"operation"`
	Outcome   string `json:"outcome"`
	Reference string `json:"reference,omitempty"`
}

func path() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".ads-systweak-activity.jsonl"), err
}
func Reference(value string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(value))) }
func Record(operation, outcome, reference string) error {
	if !enabled.Load() {
		return nil
	}
	switch operation {
	case "apply", "revert", "restore", "config_save", "config_import", "restore_plan", "plan", "command":
	default:
		return errors.New("invalid audit operation")
	}
	switch outcome {
	case "started", "succeeded", "failed", "canceled", "dry_run":
	default:
		return errors.New("invalid audit outcome")
	}
	if reference != "" {
		reference = Reference(reference)
	}
	mu.Lock()
	defer mu.Unlock()
	p, err := path()
	if err != nil {
		return err
	}
	if info, err := os.Lstat(p); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("activity log must be a regular file")
		}
		if err := os.Chmod(p, 0600); err != nil {
			return err
		}
		if info.Size() > 1024*1024 {
			if err := os.Rename(p, p+".previous"); err != nil {
				return err
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = f.Chmod(0600); err != nil {
		return err
	}
	if err = json.NewEncoder(f).Encode(Event{time.Now().UTC().Format(time.RFC3339Nano), operation, outcome, reference}); err != nil {
		return err
	}
	return f.Sync()
}

// Run records intent before mutation. A failed outcome write explicitly reports
// that the operation may already have completed; callers must inspect state.
func Run(operation, reference string, dry bool, fn func() error) error {
	if dry {
		return Record(operation, "dry_run", reference)
	}
	if err := Record(operation, "started", reference); err != nil {
		return fmt.Errorf("cannot record operation intent: %w", err)
	}
	err := fn()
	outcome := "succeeded"
	if err != nil {
		outcome = "failed"
		if errors.Is(err, context.Canceled) {
			outcome = "canceled"
		}
	}
	if logErr := Record(operation, outcome, reference); logErr != nil {
		return errors.Join(err, fmt.Errorf("operation finished but activity log could not be saved; inspect current state: %w", logErr))
	}
	return err
}
func Recent() (events []Event, err error) {
	mu.Lock()
	defer mu.Unlock()
	p, err := path()
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(p)
	if os.IsNotExist(err) {
		return []Event{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("activity log must be a regular file")
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	events = []Event{}
	scanner := bufio.NewScanner(io.LimitReader(f, 2*1024*1024))
	for scanner.Scan() {
		var e Event
		if err = json.Unmarshal(scanner.Bytes(), &e); err != nil {
			return nil, errors.New("activity log contains an invalid entry")
		}
		if !validEvent(e) {
			return nil, errors.New("activity log contains an invalid entry")
		}
		events = append(events, e)
		if len(events) > 500 {
			events = events[1:]
		}
	}
	return events, scanner.Err()
}

func validEvent(e Event) bool {
	if _, err := time.Parse(time.RFC3339Nano, e.Time); err != nil {
		return false
	}
	switch e.Operation {
	case "apply", "revert", "restore", "config_save", "config_import", "restore_plan", "plan", "command":
	default:
		return false
	}
	switch e.Outcome {
	case "started", "succeeded", "failed", "canceled", "dry_run":
	default:
		return false
	}
	return e.Reference == "" || referencePattern.MatchString(e.Reference)
}
