package tweaks

import (
	"ads-systweak/pkg/audit"
	"context"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"ads-systweak/pkg/execx"
)

// OSVersion uses numeric components: macOS 26 follows 15, not 16.
type OSVersion struct{ Major, Minor, Patch int }

func ParseOSVersion(s string) (OSVersion, error) {
	var v OSVersion
	parts := strings.Split(s, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return v, fmt.Errorf("invalid macOS version %q", s)
	}
	values := []*int{&v.Major, &v.Minor, &v.Patch}
	for i, part := range parts {
		if part == "" {
			return v, fmt.Errorf("invalid macOS version %q", s)
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return v, fmt.Errorf("invalid macOS version %q", s)
			}
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return v, err
		}
		*values[i] = n
	}
	if v.Major == 0 {
		return v, fmt.Errorf("invalid macOS version %q", s)
	}
	return v, nil
}
func (v OSVersion) less(w OSVersion) bool {
	if v.Major != w.Major {
		return v.Major < w.Major
	}
	if v.Minor != w.Minor {
		return v.Minor < w.Minor
	}
	return v.Patch < w.Patch
}

type Platform struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	Version      string `json:"version"`
	Build        string `json:"build,omitempty"`
}

var detectedPlatform = sync.OnceValues(func() (Platform, error) {
	p := Platform{OS: runtime.GOOS, Architecture: runtime.GOARCH}
	if p.OS != "darwin" {
		return p, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := (execx.OSRunner{}).Run(ctx, "/usr/bin/sw_vers")
	if err != nil {
		return p, err
	}
	for _, line := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(line, ":")
		switch k {
		case "ProductVersion":
			p.Version = strings.TrimSpace(v)
		case "BuildVersion":
			p.Build = strings.TrimSpace(v)
		}
	}
	_, err = ParseOSVersion(p.Version)
	return p, err
})
var currentPlatform = detectedPlatform

func CurrentPlatform() (Platform, error) { return currentPlatform() }

// VersionEvidence is deliberately separate from bounds. Unverified versions are
// allowed unless a known incompatibility exists; they are never labeled tested.
type VersionEvidence struct {
	Major  int    `json:"major"`
	Status string `json:"status"` // unverified, unsupported, tested
	Note   string `json:"note"`
}
type TestEvidence struct {
	Version      string `json:"version"`
	Build        string `json:"build"`
	Architecture string `json:"architecture"`
	Scope        string `json:"scope"`
}
type Metadata struct {
	Preference    string            `json:"preference,omitempty"`
	Rollback      string            `json:"rollback"`
	OneShot       bool              `json:"oneShot,omitempty"`
	MinVersion    string            `json:"minVersion,omitempty"`
	BeforeVersion string            `json:"beforeVersion,omitempty"` // exclusive upper bound
	Architectures []string          `json:"architectures"`
	Requirements  []string          `json:"requirements,omitempty"`
	Sources       []string          `json:"sources"`
	ReviewedOn    string            `json:"reviewedOn"`
	Restart       string            `json:"restart"`
	Notes         string            `json:"notes"`
	Versions      []VersionEvidence `json:"versions"`
	Tested        []TestEvidence    `json:"tested,omitempty"`
	Retired       bool              `json:"retired"`
}

type CatalogTweak struct {
	Tweak
	metadata Metadata
}

func MetadataFor(t Tweak) Metadata {
	if c, ok := t.(*CatalogTweak); ok {
		return c.metadata
	}
	return catalogMetadata(t)
}
func Unwrap(t Tweak) Tweak {
	if c, ok := t.(*CatalogTweak); ok {
		return c.Tweak
	}
	return t
}
func (m Metadata) Check(p Platform) error {
	if p.OS != "darwin" {
		return fmt.Errorf("macOS is required (host: %s)", p.OS)
	}
	if m.Retired {
		return fmt.Errorf("retired: %s", m.Notes)
	}
	v, err := ParseOSVersion(p.Version)
	if err != nil {
		return err
	}
	if m.MinVersion != "" {
		min, err := ParseOSVersion(m.MinVersion)
		if err != nil {
			return err
		}
		if v.less(min) {
			return fmt.Errorf("requires macOS %s or later; host is %s", m.MinVersion, p.Version)
		}
	}
	if m.BeforeVersion != "" {
		max, err := ParseOSVersion(m.BeforeVersion)
		if err != nil {
			return err
		}
		if !v.less(max) {
			return fmt.Errorf("unavailable on macOS %s or later: %s", m.BeforeVersion, m.Notes)
		}
	}
	for _, arch := range m.Architectures {
		if arch == p.Architecture {
			return nil
		}
	}
	return fmt.Errorf("unsupported architecture %s", p.Architecture)
}
func CompatibilityLabel(t Tweak, p Platform) string {
	m := MetadataFor(t)
	if err := m.Check(p); err != nil {
		return "Unsupported: " + err.Error()
	}
	v, _ := ParseOSVersion(p.Version)
	for _, e := range m.Versions {
		if e.Major == v.Major {
			return fmt.Sprintf("macOS %d: %s", v.Major, e.Status)
		}
	}
	return fmt.Sprintf("macOS %d: unverified", v.Major)
}
func (c *CatalogTweak) check() error {
	p, err := currentPlatform()
	if err != nil {
		return fmt.Errorf("detect macOS: %w", err)
	}
	if err := c.metadata.Check(p); err != nil {
		return err
	}
	for _, path := range c.metadata.Requirements {
		if err := checkRequirement(path); err != nil {
			return err
		}
	}
	return nil
}
func (c *CatalogTweak) Probe() ProbeResult { return c.ProbeContext(context.Background()) }
func (c *CatalogTweak) ProbeContext(ctx context.Context) ProbeResult {
	if err := c.check(); err != nil {
		return ProbeResult{State: ProbeUnsupported, Err: err}
	}
	return ProbeContext(ctx, c.Tweak)
}
func (c *CatalogTweak) IsApplied() (bool, error) { p := c.Probe(); return p.Applied, p.Err }
func (c *CatalogTweak) Apply() error {
	if DryRun {
		if err := c.check(); err != nil {
			return err
		}
	}
	return audit.Run("apply", c.ID(), DryRun, func() error {
		p := c.Probe()
		if p.State != ProbeApplied && p.State != ProbeOff {
			return fmt.Errorf("cannot apply %s: %w", c.ID(), p.Err)
		}
		return c.Tweak.Apply()
	})
}
func (c *CatalogTweak) Revert() error {
	if DryRun {
		if err := c.check(); err != nil {
			return err
		}
	}
	return audit.Run("revert", c.ID(), DryRun, func() error {
		if err := c.check(); err != nil {
			return err
		}
		return c.Tweak.Revert()
	})
}

// ProbeContext cancels context-aware probes without launching abandoned goroutines.
func ProbeContext(ctx context.Context, t Tweak) ProbeResult {
	if err := ctx.Err(); err != nil {
		return ProbeResult{State: ProbeError, Err: err}
	}
	if probe, ok := t.(interface {
		ProbeContext(context.Context) ProbeResult
	}); ok {
		return probe.ProbeContext(ctx)
	}
	return t.Probe()
}
