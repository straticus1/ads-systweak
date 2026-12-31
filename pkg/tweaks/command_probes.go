package tweaks

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

func probeValue(id, out string) ProbeResult {
	switch id {
	case "cloudflare-dns", "google-dns":
		if strings.Contains(out, "AuthorizationCreate() failed") {
			return classifyProbeError(fmt.Errorf("not authorized to query Wi-Fi DNS"), false)
		}
		if strings.Contains(out, "There aren't any DNS Servers set on") {
			return appliedProbe(false)
		}
		actual := strings.Fields(out)
		if len(actual) == 0 {
			return ProbeResult{State: ProbeError, Err: fmt.Errorf("empty DNS response")}
		}
		for _, server := range actual {
			if net.ParseIP(server) == nil {
				return ProbeResult{State: ProbeError, Err: fmt.Errorf("unexpected DNS response %q", out)}
			}
		}
		target := "1.1.1.1 1.0.0.1"
		if id == "google-dns" {
			target = "8.8.8.8 8.8.4.4"
		}
		return appliedProbe(strings.Join(actual, " ") == target)
	case "tm-no-throttle":
		value, err := strconv.Atoi(strings.TrimSpace(out))
		if err != nil || (value != 0 && value != 1) {
			return ProbeResult{State: ProbeError, Err: fmt.Errorf("unexpected I/O throttle value %q", out)}
		}
		return appliedProbe(value == 0)
	case "low-power-mode":
		profiles := parsePMSet(out)
		found, applied := false, true
		for _, name := range []string{"Battery Power", "AC Power", "UPS Power"} {
			values, ok := profiles[name]
			if !ok {
				continue
			}
			found = true
			value, ok := values["lowpowermode"]
			if !ok {
				return ProbeResult{State: ProbeUnsupported, Err: fmt.Errorf("lowpowermode unavailable in %s", name)}
			}
			if value != "0" && value != "1" {
				return ProbeResult{State: ProbeError, Err: fmt.Errorf("unexpected lowpowermode %q", value)}
			}
			applied = applied && value == "1"
		}
		if !found {
			return ProbeResult{State: ProbeError, Err: fmt.Errorf("no power profiles returned")}
		}
		return appliedProbe(applied)
	}
	return ProbeResult{State: ProbeError, Err: fmt.Errorf("unknown probe %s", id)}
}
