package tweaks

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

const networkSetup = "/usr/sbin/networksetup"
const firewall = "/usr/libexec/ApplicationFirewall/socketfilterfw"
const nvram = "/usr/sbin/nvram"

type switchTweak struct{ *CommandTweak }

func newSwitch(id, name, description string, cat TweakCategory, risk RiskLevel) Tweak {
	return &switchTweak{NewCommandTweak(id, name, description, cat, risk, "", "", "", false)}
}

var wifiDevice = regexp.MustCompile(`(?m)^Hardware Port: Wi-Fi\r?\nDevice: (en[0-9]+)\r?$`)

func wifiInterface(ctx context.Context) (string, error) {
	out, err := RunCommandContext(ctx, networkSetup, "-listallhardwareports")
	if err != nil {
		return "", err
	}
	if strings.Contains(out, "AuthorizationCreate() failed") {
		return "", fmt.Errorf("not authorized to read network hardware")
	}
	match := wifiDevice.FindStringSubmatch(out)
	if match == nil {
		return "", fmt.Errorf("no Wi-Fi hardware port found")
	}
	return match[1], nil
}
func (s *switchTweak) read(ctx context.Context) (string, error) {
	var out string
	var err error
	switch s.id {
	case "wifi-power":
		dev, e := wifiInterface(ctx)
		if e != nil {
			return "", e
		}
		out, err = RunCommandContext(ctx, networkSetup, "-getairportpower", dev)
		if err == nil {
			switch out {
			case "Wi-Fi Power (" + dev + "): On":
				return "on", nil
			case "Wi-Fi Power (" + dev + "): Off":
				return "off", nil
			}
		}
	case "firewall-stealth":
		out, err = RunCommandContext(ctx, firewall, "--getstealthmode")
		if err == nil {
			switch strings.TrimSuffix(strings.ToLower(out), ".") {
			case "firewall stealth mode is on", "firewall stealth mode is enabled", "stealth mode enabled":
				return "on", nil
			case "firewall stealth mode is off", "firewall stealth mode is disabled", "stealth mode disabled":
				return "off", nil
			}
		}
	case "mute-chime":
		out, err = RunCommandContext(ctx, nvram, "StartupMute")
		if err != nil && strings.Contains(err.Error(), "iokit/common) data was not found") {
			return "absent", nil
		}
		if err == nil {
			switch strings.Join(strings.Fields(out), " ") {
			case "StartupMute %01":
				return "on", nil
			case "StartupMute %00":
				return "off", nil
			}
		}
	}
	if err != nil {
		return "", err
	}
	return "", fmt.Errorf("unexpected %s status", s.id)
}
func (s *switchTweak) ProbeContext(ctx context.Context) ProbeResult {
	state, err := s.read(ctx)
	if err != nil {
		return classifyProbeError(err, false)
	}
	return appliedProbe(state == "on")
}
func (s *switchTweak) Probe() ProbeResult       { return s.ProbeContext(context.Background()) }
func (s *switchTweak) IsApplied() (bool, error) { p := s.Probe(); return p.Applied, p.Err }
func (s *switchTweak) validate(state string) error {
	if state == "on" || state == "off" || s.id == "mute-chime" && state == "absent" {
		return nil
	}
	return fmt.Errorf("invalid %s receipt", s.id)
}
func (s *switchTweak) set(state string) error {
	if err := s.validate(state); err != nil {
		return err
	}
	var err error
	switch s.id {
	case "wifi-power":
		dev, e := wifiInterface(context.Background())
		if e != nil {
			return e
		}
		_, err = RunCommand(networkSetup, "-setairportpower", dev, state)
	case "firewall-stealth":
		err = administer(invocation{firewall, "--setstealthmode", state})
	case "mute-chime":
		err = administer(map[string]invocation{"on": {nvram, "StartupMute=%01"}, "off": {nvram, "StartupMute=%00"}, "absent": {nvram, "-d", "StartupMute"}}[state])
	default:
		return fmt.Errorf("unknown switch %s", s.id)
	}
	if err != nil {
		return err
	}
	got, err := s.read(context.Background())
	if err != nil {
		return err
	}
	if got != state {
		return fmt.Errorf("%s change did not take effect", s.id)
	}
	return nil
}
func (s *switchTweak) Apply() error {
	if DryRun {
		return nil
	}
	before, err := s.read(context.Background())
	if err != nil {
		return err
	}
	if err = saveCommandState(s.id, before); err != nil {
		return err
	}
	return s.set("on")
}
func (s *switchTweak) Revert() error {
	if DryRun {
		return nil
	}
	before, err := loadCommandState(s.id)
	if err != nil {
		return err
	}
	if err = s.set(before); err != nil {
		return err
	}
	return consumeCommandState(s.id)
}
