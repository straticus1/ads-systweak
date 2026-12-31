package tweaks

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
)

// The AppleScript administrator prompt accepts a shell string. Only this
// boundary serializes the fixed executable and individually quoted arguments.
type invocation []string

func administer(commands ...invocation) error {
	if len(commands) == 0 {
		return errors.New("empty administrator operation")
	}
	parts := []string{}
	for _, cmd := range commands {
		if len(cmd) == 0 || !strings.HasPrefix(cmd[0], "/") {
			return errors.New("administrator tools require absolute paths")
		}
		args := []string{}
		for _, arg := range cmd {
			args = append(args, shellQuote(arg))
		}
		parts = append(parts, strings.Join(args, " "))
	}
	_, err := RunPrivileged(strings.Join(parts, " && "))
	return err
}

type managedCommand struct {
	*CommandTweak
	destination, target string
}

func newManaged(id, name, desc string, cat TweakCategory, risk RiskLevel) *managedCommand {
	return &managedCommand{CommandTweak: NewCommandTweak(id, name, desc, cat, risk, "", "", "", false)}
}
func newLink(id, name, desc string, cat TweakCategory, risk RiskLevel, destination, target string) Tweak {
	m := newManaged(id, name, desc, cat, risk)
	m.destination = destination
	m.target = target
	return RequirePaths(m, target)
}
func (m *managedCommand) capture(ctx context.Context) (string, error) {
	switch m.id {
	case "google-dns", "cloudflare-dns":
		return RunCommandContext(ctx, networkSetup, "-getdnsservers", "Wi-Fi")
	case "tm-no-throttle":
		return RunCommandContext(ctx, "/usr/sbin/sysctl", "-n", "debug.lowpri_throttle_enabled")
	case "low-power-mode":
		return RunCommandContext(ctx, "/usr/bin/pmset", "-g", "custom")
	case "verbose-boot":
		out, err := RunCommandContext(ctx, nvram, "boot-args")
		if err != nil && strings.Contains(err.Error(), "iokit/common) data was not found") {
			return "", nil
		}
		if err == nil && out != "boot-args" && !strings.HasPrefix(out, "boot-args\t") {
			return "", errors.New("unexpected boot argument response")
		}
		return out, err
	case "disable-spotlight":
		return RunCommandContext(ctx, "/usr/bin/mdutil", "-s", "/")
	case "disable-gatekeeper":
		return RunCommandContext(ctx, "/usr/sbin/spctl", "--status")
	}
	if m.destination == "" {
		return "", errors.New("unknown command")
	}
	path, err := os.Readlink(m.destination)
	if os.IsNotExist(err) {
		return "", nil
	}
	return path, err
}
func (m *managedCommand) ProbeContext(ctx context.Context) ProbeResult {
	out, err := m.capture(ctx)
	if err != nil {
		return classifyProbeError(err, false)
	}
	switch m.id {
	case "verbose-boot":
		return appliedProbe(slices.Contains(strings.Fields(out), "-v"))
	case "disable-gatekeeper":
		if out == "assessments disabled" || out == "assessments enabled" {
			return appliedProbe(out == "assessments disabled")
		}
	case "disable-spotlight":
		if strings.Contains(out, "Index is read-only.") {
			return ProbeResult{State: ProbeUnsupported, Err: errors.New("startup index is read-only. Check volume-specific Spotlight settings")}
		}
		if strings.Contains(out, "Indexing disabled.") || strings.Contains(out, "Indexing enabled.") {
			return appliedProbe(strings.Contains(out, "Indexing disabled."))
		}
	case "google-dns", "cloudflare-dns", "tm-no-throttle", "low-power-mode":
		return probeValue(m.id, out)
	default:
		return appliedProbe(out == m.target)
	}
	return ProbeResult{State: ProbeError, Err: fmt.Errorf("unexpected %s response", m.id)}
}
func (m *managedCommand) Probe() ProbeResult       { return m.ProbeContext(context.Background()) }
func (m *managedCommand) IsApplied() (bool, error) { p := m.Probe(); return p.Applied, p.Err }
func (m *managedCommand) commands(original string, restore bool) ([]invocation, error) {
	bad := fmt.Errorf("invalid captured state for %s", m.id)
	one := func(args ...string) ([]invocation, error) { return []invocation{args}, nil }
	switch m.id {
	case "disable-spotlight":
		if restore {
			return one("/usr/bin/mdutil", "-i", "on", "-a")
		}
		return one("/usr/bin/mdutil", "-i", "off", "-a")
	case "disable-gatekeeper":
		if restore {
			return one("/usr/sbin/spctl", "--master-enable")
		}
		return one("/usr/sbin/spctl", "--master-disable")
	case "google-dns", "cloudflare-dns":
		servers := strings.Fields(original)
		if strings.HasPrefix(original, "There aren't any DNS Servers set on Wi-Fi") {
			servers = []string{"empty"}
		} else {
			if len(servers) == 0 {
				return nil, bad
			}
			for _, s := range servers {
				if net.ParseIP(s) == nil {
					return nil, bad
				}
			}
		}
		if !restore {
			servers = []string{"1.1.1.1", "1.0.0.1"}
			if m.id == "google-dns" {
				servers = []string{"8.8.8.8", "8.8.4.4"}
			}
		}
		return one(append([]string{networkSetup, "-setdnsservers", "Wi-Fi"}, servers...)...)
	case "low-power-mode":
		values := parsePMSet(original)
		var cmds []invocation
		for _, profile := range [][2]string{{"AC Power", "-c"}, {"Battery Power", "-b"}, {"UPS Power", "-u"}} {
			if v, ok := values[profile[0]]; ok {
				value := v["lowpowermode"]
				if value != "1" && value != "0" {
					return nil, bad
				}
				if !restore {
					value = "1"
				}
				cmds = append(cmds, invocation{"/usr/bin/pmset", profile[1], "lowpowermode", value})
			}
		}
		if len(cmds) == 0 {
			return nil, bad
		}
		return cmds, nil
	case "tm-no-throttle":
		if original != "0" && original != "1" {
			return nil, bad
		}
		if !restore {
			original = "0"
		}
		return one("/usr/sbin/sysctl", "debug.lowpri_throttle_enabled="+original)
	case "verbose-boot":
		if original != "" && original != "boot-args" && !strings.HasPrefix(original, "boot-args\t") {
			return nil, bad
		}
		value := strings.TrimPrefix(strings.TrimPrefix(original, "boot-args"), "\t")
		if restore && original == "" {
			return one(nvram, "-d", "boot-args")
		}
		if !restore {
			value = AddBootArgument(value, "-v")
		}
		return one(nvram, "boot-args="+value)
	}
	if m.destination == "" || original == "__NON_SYMLINK__" || strings.HasPrefix(original, "-") {
		return nil, bad
	}
	if restore && original == "" {
		return one("/bin/rm", "-f", m.destination)
	}
	target := m.target
	if restore {
		target = original
	}
	return []invocation{{"/bin/mkdir", "-p", "/usr/local/bin"}, {"/bin/ln", "-sfn", target, m.destination}}, nil
}
func (m *managedCommand) legacyInverse() bool {
	return m.id == "disable-spotlight" || m.id == "disable-gatekeeper"
}
func (m *managedCommand) change(restore bool) error {
	if DryRun {
		fmt.Printf("[DRY RUN] %s restore=%t\n", m.id, restore)
		return nil
	}
	var original string
	var err error
	if !m.legacyInverse() {
		if restore {
			original, err = loadCommandState(m.id)
		} else {
			original, err = m.capture(context.Background())
		}
		if err != nil {
			return err
		}
	}
	cmds, err := m.commands(original, restore)
	if err != nil {
		return err
	}
	if restore && m.destination != "" {
		current, err := os.Readlink(m.destination)
		if err != nil || current != m.target {
			return errors.New("refusing to replace a changed link")
		}
	}
	if !restore && !m.legacyInverse() {
		if err := saveCommandState(m.id, original); err != nil {
			return err
		}
	}
	if err := administer(cmds...); err != nil {
		return err
	}
	if restore && !m.legacyInverse() {
		return consumeCommandState(m.id)
	}
	return nil
}
func (m *managedCommand) Apply() error  { return m.change(false) }
func (m *managedCommand) Revert() error { return m.change(true) }
