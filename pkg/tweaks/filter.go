package tweaks

import "strings"

type Filter struct{ Search, Category, Risk, Availability, Restart, Tested string }

func (f Filter) Matches(t Tweak, p Platform) bool {
	m := MetadataFor(t)
	if f.Category != "" && !strings.EqualFold(f.Category, string(t.Category())) || f.Risk != "" && !strings.EqualFold(f.Risk, string(t.RiskLevel())) {
		return false
	}
	if f.Availability != "" && f.Availability != "all" && (f.Availability == "available") != (m.Check(p) == nil) {
		return false
	}
	if !strings.Contains(strings.ToLower(m.Restart), strings.ToLower(f.Restart)) {
		return false
	}
	if f.Tested != "" {
		last := m.LastTested()
		if last != f.Tested && !strings.HasPrefix(last, f.Tested+".") {
			return false
		}
	}
	return strings.Contains(strings.ToLower(strings.Join([]string{t.ID(), t.Name(), t.Description(), m.Preference}, " ")), strings.ToLower(strings.TrimSpace(f.Search)))
}

func (m Metadata) LastTested() string {
	last := "none"
	var best OSVersion
	for _, e := range m.Tested {
		if v, err := ParseOSVersion(e.Version); err == nil && best.less(v) {
			last = e.Version
			best = v
		}
	}
	return last
}

func Remediation(s ProbeState) string {
	switch s {
	case ProbePermissionDenied:
		return "Check app permissions and managed restrictions, then retry."
	case ProbeUnsupported:
		return "Review version, architecture and hardware requirements in compatibility details."
	case ProbeError:
		return "Retry after closing the affected app. Run doctor if the check still fails."
	}
	return ""
}
