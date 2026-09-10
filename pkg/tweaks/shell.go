package tweaks

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ads-systweak/pkg/execx"
)

var commandRunner execx.Runner = execx.OSRunner{}

// RunShell executes an arbitrary shell command
func RunShell(command string) (string, error) {
	if Verbose {
		fmt.Printf("[EXEC] %s\n", command)
	}
	return commandRunner.Run(context.Background(), "/bin/sh", "-c", command)
}

// RunCommand executes a program directly. Use this for all user-derived arguments.
func RunCommand(name string, args ...string) (string, error) {
	if Verbose {
		fmt.Printf("[EXEC] %s %s\n", name, strings.Join(args, " "))
	}
	return RunCommandContext(context.Background(), name, args...)
}

// CheckDefaultsBool checks if a boolean default is set to true
func CheckDefaultsBool(domain, key string) (bool, error) {
	out, err := CheckDefaultsString(domain, key)
	if err != nil || out == "" {
		return false, err
	}
	value, ok := parseDefaultsBool(out)
	if !ok {
		return false, fmt.Errorf("unexpected boolean value %q", out)
	}
	return value, nil
}

func CheckDefaultsString(domain, key string) (string, error) {
	out, err := RunCommand("/usr/bin/defaults", "read", domain, key)
	if err != nil && classifyProbeError(err, true).State == ProbeOff {
		return "", nil
	}
	return out, err
}

func WriteDefaultsBool(domain, key string, val bool) error {
	_, err := RunCommand("/usr/bin/defaults", "write", domain, key, "-bool", strconv.FormatBool(val))
	return err
}

func WriteDefaultsString(domain, key, val string) error {
	_, err := RunCommand("/usr/bin/defaults", "write", domain, key, "-string", val)
	return err
}

func DeleteDefaultsKey(domain, key string) error {
	_, err := RunCommand("/usr/bin/defaults", "delete", domain, key)
	return err
}

// RestartApp signals an existing process; macOS relaunches system UI services.
func RestartApp(appName string) error {
	_, err := RunCommand("/usr/bin/killall", appName)
	var commandErr *execx.CommandError
	if errors.As(err, &commandErr) && strings.Contains(commandErr.Stderr, "No matching processes belonging to you were found") {
		return nil // The preference will take effect when the app next launches.
	}
	return err
}

// RunPrivileged runs a script via osascript to prompt for admin privileges
func RunPrivileged(command string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return commandRunner.Run(ctx, "/usr/bin/osascript", "-e", execx.AdministratorScript(command))
}

func RunCommandContext(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return commandRunner.Run(ctx, name, args...)
}
