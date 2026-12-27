package check

import (
	"context"
	"strings"

	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Smart health statuses.
const (
	SmartPass  = "PASS"
	SmartFail  = "FAIL"
	SmartSkip  = "SKIP"
	SmartError = "ERROR"
)

// SmartHealth runs `smartctl -H <device>` and classifies its output.
// Unexpected command failures return SmartError; unsupported/virtual/RAID
// devices and permission limitations on health support return SmartSkip.
func SmartHealth(ctx context.Context, env *plugin.Env, device string) (string, string) {
	res, err := Run(ctx, env, []string{"smartctl", "-H", device}, true)
	out := strings.TrimSpace(res.Stdout)
	if out == "" {
		out = strings.TrimSpace(res.Stderr)
	}
	low := strings.ToLower(out)
	if strings.Contains(low, "overall-health self-assessment test result: passed") ||
		strings.Contains(low, "self-assessment test result: passed") {
		return SmartPass, summarizeSmart(out)
	}
	if strings.Contains(low, "overall-health self-assessment test result: failed") ||
		strings.Contains(low, "self-assessment test result: failed") ||
		strings.Contains(low, "disk is failing") {
		return SmartFail, summarizeSmart(out)
	}
	skipPatterns := []string{
		"unable to detect device type", "unknown usb bridge", "smart support is: unavailable",
		"does not support smart", "not support smart", "drive is in standby", "standby",
		"unsupported", "raid", "virtual", "nvme unsupported", "cannot read smart",
		"no such device", "device not found", "could not", "permission denied",
		"operation not permitted", "failed: command not supported", "inquiry failed",
	}
	if strings.Contains(low, "failed!") {
		return SmartFail, summarizeSmart(out)
	}
	for _, p := range skipPatterns {
		if strings.Contains(low, p) {
			return SmartSkip, summarizeSmart(out)
		}
	}
	if err != nil {
		return SmartError, "smartctl failed: " + err.Error()
	}
	if IsNotFound(res) {
		return SmartError, "smartctl not found: " + summarizeSmart(out)
	}
	if res.ExitCode != 0 {
		// smartctl uses bitmask exit codes; bit 4 means a failing health
		// assertion, other bits are usually unsupported/vendor-specific.
		return SmartError, summarizeSmart(out)
	}
	return SmartSkip, summarizeSmart(out)
}

func summarizeSmart(out string) string {
	lines := Lines(out)
	if len(lines) == 0 {
		return ""
	}
	// Prefer the health result line and the model/serial line.
	var keep []string
	for _, l := range lines {
		low := strings.ToLower(l)
		if strings.Contains(low, "smart overall-health") ||
			strings.Contains(low, "self-assessment test result") ||
			strings.Contains(low, "device model") ||
			strings.Contains(low, "model number") ||
			strings.Contains(low, "serial number") {
			keep = append(keep, l)
		}
	}
	if len(keep) == 0 {
		if len(lines) > 3 {
			lines = lines[:3]
		}
		keep = lines
	}
	return strings.Join(keep, "; ")
}
