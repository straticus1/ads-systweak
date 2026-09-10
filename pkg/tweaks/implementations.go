package tweaks

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"ads-systweak/pkg/backup"
)

var (
	saveDefaultsBackup    = backup.SaveBackup
	restoreDefaultsBackup = backup.Restore
)

type DefaultsTweak struct {
	id          string
	name        string
	desc        string
	cat         TweakCategory
	risk        RiskLevel
	domain      string
	key         string
	valType     string // bool, string, int, float
	targetVal   interface{}
	restartApp  string
	currentHost bool
}

func NewDefaultsTweak(id, name, desc string, cat TweakCategory, risk RiskLevel, domain, key, valType string, targetVal interface{}, restart string) *DefaultsTweak {
	return &DefaultsTweak{id, name, desc, cat, risk, domain, key, valType, targetVal, restart, false}
}

func (d *DefaultsTweak) ID() string              { return d.id }
func (d *DefaultsTweak) Name() string            { return d.name }
func (d *DefaultsTweak) Description() string     { return d.desc }
func (d *DefaultsTweak) Category() TweakCategory { return d.cat }
func (d *DefaultsTweak) RiskLevel() RiskLevel    { return d.risk }

func (d *DefaultsTweak) IsApplied() (bool, error) {
	result := d.Probe()
	return result.Applied, result.Err
}

func (d *DefaultsTweak) Probe() ProbeResult { return d.ProbeContext(context.Background()) }

func (d *DefaultsTweak) ProbeContext(ctx context.Context) ProbeResult {
	args := []string{"read", d.domain, d.key}
	if d.currentHost {
		args = append([]string{"-currentHost"}, args...)
	}
	out, err := RunCommandContext(ctx, "/usr/bin/defaults", args...)
	if err != nil {
		return classifyProbeError(err, true)
	}
	out = strings.TrimSpace(out)

	if d.valType == "bool" {
		target, ok := d.targetVal.(bool)
		if !ok {
			err := fmt.Errorf("internal type error: expected bool for %s", d.ID())
			return ProbeResult{State: ProbeError, Err: err}
		}
		actual, ok := parseDefaultsBool(out)
		if !ok {
			err := fmt.Errorf("unexpected boolean value %q for %s", out, d.ID())
			return ProbeResult{State: ProbeError, Err: err}
		}
		return appliedProbe(actual == target)
	}

	switch d.valType {
	case "int":
		actual, err := strconv.ParseInt(out, 10, 64)
		target, targetErr := strconv.ParseInt(fmt.Sprint(d.targetVal), 10, 64)
		if err != nil || targetErr != nil {
			return ProbeResult{State: ProbeError, Err: fmt.Errorf("invalid integer value for %s: %q", d.id, out)}
		}
		return appliedProbe(actual == target)
	case "float":
		actual, err := strconv.ParseFloat(out, 64)
		target, targetErr := strconv.ParseFloat(fmt.Sprint(d.targetVal), 64)
		if err != nil || targetErr != nil || math.IsNaN(actual) || math.IsInf(actual, 0) || math.IsNaN(target) || math.IsInf(target, 0) {
			return ProbeResult{State: ProbeError, Err: fmt.Errorf("invalid floating point value for %s: %q", d.id, out)}
		}
		// defaults may print a stored float with a different decimal representation.
		return appliedProbe(math.Abs(actual-target) <= 1e-7*math.Max(1, math.Abs(target)))
	case "string":
		return appliedProbe(out == fmt.Sprint(d.targetVal))
	default:
		return ProbeResult{State: ProbeError, Err: fmt.Errorf("unsupported preference type %q", d.valType)}
	}
}

func (d *DefaultsTweak) writeArgs() ([]string, error) {
	value := fmt.Sprint(d.targetVal)
	switch d.valType {
	case "bool":
		if _, ok := d.targetVal.(bool); !ok {
			return nil, fmt.Errorf("expected bool for %s", d.id)
		}
	case "int":
		if _, err := strconv.ParseInt(value, 10, 64); err != nil {
			return nil, fmt.Errorf("invalid integer target for %s: %w", d.id, err)
		}
	case "float":
		v, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("invalid float target for %s", d.id)
		}
	case "string":
		if _, ok := d.targetVal.(string); !ok {
			return nil, fmt.Errorf("expected string for %s", d.id)
		}
	default:
		return nil, fmt.Errorf("unsupported preference type %q", d.valType)
	}
	args := []string{"write", d.domain, d.key, "-" + d.valType, value}
	if d.currentHost {
		args = append([]string{"-currentHost"}, args...)
	}
	return args, nil
}

func (d *DefaultsTweak) Apply() error {
	args, err := d.writeArgs()
	if err != nil {
		return err
	}
	if DryRun {
		fmt.Printf("[DRY RUN] Apply DefaultsTweak (%s): defaults %q\n", d.id, args)
		return nil
	}
	if err := d.save(); err != nil {
		return fmt.Errorf("back up %s/%s: %w", d.domain, d.key, err)
	}
	if _, err := RunCommand("/usr/bin/defaults", args...); err != nil {
		return err
	}
	if d.restartApp != "" {
		return RestartApp(d.restartApp)
	}
	return nil
}

func (d *DefaultsTweak) Revert() error {
	if DryRun {
		fmt.Printf("[DRY RUN] Restore DefaultsTweak (%s) from backup\n", d.id)
		return nil
	}

	if err := d.restore(); err != nil {
		return fmt.Errorf("restore %s/%s: %w", d.domain, d.key, err)
	}
	if d.restartApp != "" {
		if err := RestartApp(d.restartApp); err != nil {
			return err
		}
	}
	return nil
}

type CommandTweak struct {
	id        string
	name      string
	desc      string
	cat       TweakCategory
	risk      RiskLevel
	checkCmd  string
	applyCmd  string
	revertCmd string
	runAsRoot bool
}

func NewCommandTweak(id, name, desc string, cat TweakCategory, risk RiskLevel, check, apply, revert string, root bool) *CommandTweak {
	return &CommandTweak{id, name, desc, cat, risk, check, apply, revert, root}
}

func (c *CommandTweak) ID() string              { return c.id }
func (c *CommandTweak) Name() string            { return c.name }
func (c *CommandTweak) Description() string     { return c.desc }
func (c *CommandTweak) Category() TweakCategory { return c.cat }
func (c *CommandTweak) RiskLevel() RiskLevel    { return c.risk }

func (c *CommandTweak) IsApplied() (bool, error) {
	result := c.Probe()
	return result.Applied, result.Err
}

func (c *CommandTweak) Probe() ProbeResult {
	out, err := RunShell(c.checkCmd)
	if err != nil {
		return classifyProbeError(err, false)
	}
	normalized := strings.ToLower(strings.TrimSpace(out))
	value, ok := parseDefaultsBool(normalized)
	if !ok {
		return ProbeResult{State: ProbeError, Err: fmt.Errorf("unexpected probe output for %s: %q", c.id, out)}
	}
	return appliedProbe(value)
}

func parseDefaultsBool(value string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes":
		return true, true
	case "0", "false", "no":
		return false, true
	default:
		return false, false
	}
}

func appliedProbe(applied bool) ProbeResult {
	if applied {
		return ProbeResult{State: ProbeApplied, Applied: true}
	}
	return ProbeResult{State: ProbeOff}
}

func classifyProbeError(err error, missingIsOff bool) ProbeResult {
	text := strings.ToLower(err.Error())
	if missingIsOff && strings.Contains(text, "does not exist") {
		return ProbeResult{State: ProbeOff}
	}
	if strings.Contains(text, "permission denied") || strings.Contains(text, "not permitted") || strings.Contains(text, "not authorized") {
		return ProbeResult{State: ProbePermissionDenied, Err: err}
	}
	if strings.Contains(text, "executable file not found") || strings.Contains(text, "no such file or directory") {
		return ProbeResult{State: ProbeUnsupported, Err: err}
	}
	return ProbeResult{State: ProbeError, Err: err}
}

func (c *CommandTweak) Apply() error {
	if DryRun {
		fmt.Printf("[DRY RUN] Apply CommandTweak (%s): %s (Root: %v)\n", c.id, c.applyCmd, c.runAsRoot)
		return nil
	}
	if c.runAsRoot {
		_, err := RunPrivileged(c.applyCmd)
		return err
	}
	_, err := RunShell(c.applyCmd)
	return err
}

func (c *CommandTweak) Revert() error {
	if DryRun {
		fmt.Printf("[DRY RUN] Revert CommandTweak (%s): %s (Root: %v)\n", c.id, c.revertCmd, c.runAsRoot)
		return nil
	}
	if c.runAsRoot {
		_, err := RunPrivileged(c.revertCmd)
		return err
	}
	_, err := RunShell(c.revertCmd)
	return err
}

func (d *DefaultsTweak) save() error {
	if d.currentHost {
		return saveHostBackup(d.domain, d.key)
	}
	return saveDefaultsBackup(d.domain, d.key)
}
func (d *DefaultsTweak) restore() error {
	if d.currentHost {
		return restoreHostBackup(d.domain, d.key)
	}
	return restoreDefaultsBackup(d.domain, d.key)
}

var saveHostBackup = backup.SaveCurrentHost
var restoreHostBackup = backup.RestoreCurrentHost

func ForCurrentHost(d *DefaultsTweak) *DefaultsTweak { d.currentHost = true; return d }
