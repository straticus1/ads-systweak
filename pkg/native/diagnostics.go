// Package native exposes bounded, read-only macOS diagnostics.
package native

import (
	"ads-systweak/pkg/execx"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"
)

type Section struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var Sections = []Section{{"power", "Power and battery"}, {"disks", "Disks and mount policies"}, {"backups", "APFS and Time Machine"}, {"services", "App background services"}, {"network", "App VPN configuration"}, {"logs", "Recent system-tool errors"}, {"permissions", "Privacy permissions"}, {"endpoint", "Endpoint Security readiness"}}

type Result struct {
	ID       string   `json:"id"`
	Status   string   `json:"status"`
	Summary  string   `json:"summary"`
	Data     any      `json:"data,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

func Valid(id string) bool {
	for _, s := range Sections {
		if s.ID == id {
			return true
		}
	}
	return false
}

// Native frameworks run in a disposable copy of this executable. A blocked XPC
// request can therefore be canceled without leaking a thread in the GUI process.
func init() {
	if len(os.Args) != 3 || os.Args[1] != "__ads_native_probe" {
		return
	}
	runtime.LockOSThread()
	if !Valid(os.Args[2]) || os.Args[2] == "backups" {
		os.Exit(2)
	}
	result := collectNative(os.Args[2])
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

var scanSlots = make(chan struct{}, 2)

func Collect(ctx context.Context, id string) (Result, error) {
	if !Valid(id) {
		return Result{}, fmt.Errorf("unknown diagnostic %q", id)
	}
	select {
	case scanSlots <- struct{}{}:
		defer func() { <-scanSlots }()
	default:
		return Result{}, fmt.Errorf("native diagnostics are busy; try again shortly")
	}
	return collect(ctx, id, execx.OSRunner{})
}
func collect(ctx context.Context, id string, runner execx.Runner) (Result, error) {
	if !Valid(id) {
		return Result{}, fmt.Errorf("unknown diagnostic %q", id)
	}
	if runtime.GOOS != "darwin" {
		return Result{ID: id, Status: "unavailable", Summary: "Requires macOS."}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if id == "backups" {
		return backups(ctx, runner), ctx.Err()
	}
	executable, err := os.Executable()
	if err != nil {
		return Result{}, err
	}
	out, err := runner.Run(ctx, executable, "__ads_native_probe", id)
	if err != nil {
		return Result{}, err
	}
	var result Result
	if err = json.Unmarshal([]byte(out), &result); err != nil {
		return Result{}, fmt.Errorf("invalid native response: %w", err)
	}
	if result.ID != id || (result.Status != "ok" && result.Status != "partial" && result.Status != "unavailable") {
		return Result{}, fmt.Errorf("invalid native diagnostic result")
	}
	return result, nil
}
func backups(ctx context.Context, runner execx.Runner) Result {
	r := Result{ID: "backups", Status: "ok", Summary: "Read-only snapshot inventory for the startup volume and current Time Machine activity."}
	data := map[string]string{}
	for _, c := range []struct {
		key, name string
		args      []string
	}{{"apfsSnapshots", "/usr/sbin/diskutil", []string{"apfs", "listSnapshots", "/"}}, {"timeMachineSnapshots", "/usr/bin/tmutil", []string{"listlocalsnapshots", "/"}}, {"timeMachineStatus", "/usr/bin/tmutil", []string{"status"}}} {
		if ctx.Err() != nil {
			break
		}
		child, cancel := context.WithTimeout(ctx, 6*time.Second)
		out, err := runner.Run(child, c.name, c.args...)
		cancel()
		if err != nil {
			r.Status = "partial"
			r.Warnings = append(r.Warnings, c.key+": "+err.Error())
			continue
		}
		if len(out) > 65536 {
			out = out[:65536]
			r.Status = "partial"
			r.Warnings = append(r.Warnings, c.key+": output truncated")
		}
		data[c.key] = out
	}
	r.Data = data
	return r
}
