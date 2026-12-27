// Package check contains small helpers shared by the inspection plugins.
package check

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Finding builds a plugin-reported finding.
func Finding(metric string, verdict plugin.Verdict, actual float64, actualOK bool, expected, message string) plugin.Finding {
	return plugin.Finding{Metric: metric, Actual: actual, ActualOK: actualOK, Expected: expected, Verdict: verdict, Message: message}
}

// Text builds a categorical finding (no numeric actual value).
func Text(metric string, verdict plugin.Verdict, expected, message string) plugin.Finding {
	return Finding(metric, verdict, 0, false, expected, message)
}

// Pass/Warn/Fail/Skip/Error are shorthand constructors for categorical findings.
func Pass(metric, expected, message string) plugin.Finding {
	return Text(metric, plugin.Pass, expected, message)
}
func Warn(metric, expected, message string) plugin.Finding {
	return Text(metric, plugin.Warn, expected, message)
}
func Fail(metric, expected, message string) plugin.Finding {
	return Text(metric, plugin.Fail, expected, message)
}
func Skip(metric, expected, message string) plugin.Finding {
	return Text(metric, plugin.Skip, expected, message)
}
func Error(metric, expected, message string) plugin.Finding {
	return Text(metric, plugin.Error, expected, message)
}

// NumPass/NumWarn/NumFail/NumSkip build numeric findings with an actual value.
func NumPass(metric string, actual float64, expected, message string) plugin.Finding {
	return Finding(metric, plugin.Pass, actual, true, expected, message)
}
func NumWarn(metric string, actual float64, expected, message string) plugin.Finding {
	return Finding(metric, plugin.Warn, actual, true, expected, message)
}
func NumFail(metric string, actual float64, expected, message string) plugin.Finding {
	return Finding(metric, plugin.Fail, actual, true, expected, message)
}
func NumSkip(metric string, actual float64, expected, message string) plugin.Finding {
	return Finding(metric, plugin.Skip, actual, true, expected, message)
}

// Round1/Round2 round a value for display.
func Round1(v float64) float64 { return math.Round(v*10) / 10 }
func Round2(v float64) float64 { return math.Round(v*100) / 100 }

// IntOption reads an integer option with a default.
func IntOption(options map[string]any, key string, def int) (int, error) {
	v, ok, err := plugin.OptionInt(options, key)
	if err != nil {
		return 0, err
	}
	if !ok {
		return def, nil
	}
	return v, nil
}

// FloatOption reads a float option with a default.
func FloatOption(options map[string]any, key string, def float64) (float64, error) {
	v, ok, err := plugin.OptionFloat(options, key)
	if err != nil {
		return 0, err
	}
	if !ok {
		return def, nil
	}
	return v, nil
}

// BoolOption reads a boolean option with a default. YAML decodes bools as
// bool; JSON/check-param values may arrive as strings.
func BoolOption(options map[string]any, key string, def bool) (bool, error) {
	v, ok := options[key]
	if !ok || v == nil {
		return def, nil
	}
	switch t := v.(type) {
	case bool:
		return t, nil
	case string:
		b, err := strconv.ParseBool(strings.TrimSpace(t))
		if err != nil {
			return false, fmt.Errorf("option %s must be true or false", key)
		}
		return b, nil
	case int:
		return t != 0, nil
	case float64:
		return t != 0, nil
	default:
		return false, fmt.Errorf("option %s must be true or false", key)
	}
}

// StringOption reads a string option with a default.
func StringOption(options map[string]any, key, def string) string {
	if v := plugin.OptionString(options, key); v != "" {
		return v
	}
	return def
}

// StringsOption reads a string list option with a default.
func StringsOption(options map[string]any, key string, def []string) ([]string, error) {
	v, ok, err := plugin.OptionStrings(options, key)
	if err != nil {
		return nil, err
	}
	if !ok || len(v) == 0 {
		return def, nil
	}
	return v, nil
}

// MapOption reads a string-map option (YAML map[string]any or map[string]string).
func MapOption(options map[string]any, key string) map[string]string {
	v, ok := options[key]
	if !ok || v == nil {
		return nil
	}
	out := map[string]string{}
	switch t := v.(type) {
	case map[string]string:
		for k, val := range t {
			out[k] = val
		}
	case map[string]any:
		for k, val := range t {
			out[k] = fmt.Sprint(val)
		}
	case map[any]any:
		for k, val := range t {
			out[fmt.Sprint(k)] = fmt.Sprint(val)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Run runs a command via env.Exec.
func Run(ctx context.Context, env *plugin.Env, argv []string, sudo bool) (node.Result, error) {
	return env.Exec.Run(ctx, argv, node.RunOptions{Sudo: sudo})
}

// RunShell runs a POSIX shell script with optional positional arguments.
func RunShell(ctx context.Context, env *plugin.Env, script string, sudo bool, args ...string) (node.Result, error) {
	argv := append([]string{"sh", "-c", script, "sh"}, args...)
	return env.Exec.Run(ctx, argv, node.RunOptions{Sudo: sudo})
}

// Lines splits output into trimmed, non-empty lines.
func Lines(s string) []string {
	out := make([]string, 0)
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// Trim strips surrounding whitespace.
func Trim(s string) string { return strings.TrimSpace(s) }

// IsNotFound reports whether a command result looks like a missing tool.
func IsNotFound(res node.Result) bool {
	return res.ExitCode == 127 || res.ExitCode == 126
}

// IsPermissionError reports whether output looks like a permission failure.
func IsPermissionError(out string) bool {
	l := strings.ToLower(out)
	return strings.Contains(l, "permission denied") || strings.Contains(l, "operation not permitted")
}

// FirstNonEmpty returns the first non-empty trimmed line.
func FirstNonEmpty(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

// CpuInfo is the parsed subset of /proc/cpuinfo used by the AMD plugins.
type CpuInfo struct {
	VendorID  string
	ModelName string
	Family    int
	Model     int
	Flags     map[string]bool
	Threads   int
}

// ReadCPUInfo parses /proc/cpuinfo from a command result.
func ReadCPUInfo(out string) CpuInfo {
	ci := CpuInfo{Flags: map[string]bool{}}
	blocks := strings.Split(out, "\n\n")
	first := true
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, ":") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		switch k {
		case "processor":
			ci.Threads++
		case "vendor_id":
			if ci.VendorID == "" {
				ci.VendorID = v
			}
		case "model name":
			if ci.ModelName == "" {
				ci.ModelName = v
			}
		case "cpu family":
			if first {
				ci.Family, _ = strconv.Atoi(v)
			}
		case "model":
			if first {
				ci.Model, _ = strconv.Atoi(v)
			}
		case "flags", "Features":
			for _, f := range strings.Fields(v) {
				ci.Flags[f] = true
			}
		}
		first = false
	}
	_ = blocks
	return ci
}

// IsAMD reports whether CpuInfo is an AMD CPU.
func (c CpuInfo) IsAMD() bool {
	if strings.EqualFold(strings.TrimSpace(c.VendorID), "AuthenticAMD") {
		return true
	}
	return strings.Contains(strings.ToUpper(c.ModelName), "AMD")
}

// IsRome reports whether an AMD CPU is an EPYC Rome (Zen 2, family 23 model 49).
func (c CpuInfo) IsRome() bool {
	if !c.IsAMD() {
		return false
	}
	if c.Family == 23 && c.Model == 49 {
		return true
	}
	upper := strings.ToUpper(c.ModelName)
	if strings.Contains(upper, "EPYC") {
		// EPYC 7002 series and OEM Rome parts such as 7B12/7B13/7H12.
		for _, tok := range strings.Fields(upper) {
			if len(tok) == 4 && tok[0] == '7' && tok[1] == 'B' {
				return true
			}
			if len(tok) == 5 && tok[0] == '7' && tok[1] == 'H' && tok[2] == '1' && tok[3] == '2' {
				return true
			}
			if len(tok) == 4 && tok[0] == '7' && tok[3] == '2' {
				return true
			}
		}
	}
	return false
}

// ReadCPUInfoCmd reads /proc/cpuinfo.
func ReadCPUInfoCmd(ctx context.Context, env *plugin.Env) (CpuInfo, node.Result, error) {
	res, err := Run(ctx, env, []string{"cat", "/proc/cpuinfo"}, false)
	if err != nil {
		return CpuInfo{}, res, err
	}
	return ReadCPUInfo(res.Stdout), res, nil
}
