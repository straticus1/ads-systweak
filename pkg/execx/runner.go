// Package execx provides the process-execution boundary used by system tools.
package execx

import (
	"ads-systweak/pkg/audit"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Runner executes a program directly with an argument vector.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// OSRunner executes programs using os/exec without invoking a shell.
type OSRunner struct{}

// CommandError describes a failed program and preserves its stderr output.
type CommandError struct {
	Name   string
	Args   []string
	Stderr string
	Err    error
}

func (e *CommandError) Error() string {
	return fmt.Sprintf("%s failed: %v; stderr: %s", e.Name, e.Err, e.Stderr)
}

func (e *CommandError) Unwrap() error { return e.Err }

// Run executes name directly and returns stdout with surrounding whitespace removed.
func (OSRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	out, err := run(ctx, name, args...)
	return strings.TrimSpace(out), err
}

// RunRaw preserves stdout for exact string preference capture.
func (OSRunner) RunRaw(ctx context.Context, name string, args ...string) (string, error) {
	return run(ctx, name, args...)
}
func run(ctx context.Context, name string, args ...string) (output string, resultErr error) {
	defer func() {
		outcome := "succeeded"
		if resultErr != nil {
			outcome = "failed"
		}
		if ctx.Err() != nil {
			outcome = "canceled"
		}
		if err := audit.Record("command", outcome, filepath.Base(name)); err != nil {
			fmt.Fprintln(os.Stderr, "Activity log could not record command outcome.")
		}
	}()
	if _, deadline := ctx.Deadline(); !deadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = time.Second
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return "", &CommandError{
			Name:   name,
			Args:   append([]string(nil), args...),
			Stderr: strings.TrimSpace(stderr.String()),
			Err:    err,
		}
	}
	return stdout.String(), nil
}

// AdministratorScript creates an AppleScript command without adding another shell layer.
func AdministratorScript(command string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"\r", `\r`,
		"\n", `\n`,
	)
	return `do shell script "` + replacer.Replace(command) + `" with administrator privileges`
}
