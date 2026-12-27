// Package dmi implements server manufacturer, model and production-date checks
// using dmidecode with an optional IPMI FRU fallback for the date.
package dmi

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the dmi plugin.
var Descriptor = plugin.Descriptor{
	Name:        "dmi",
	Category:    "hardware",
	Version:     "1.0.0",
	Description: "DMI checks: server manufacturer, model and production date/age",
	Checks:      []string{"dmi"},
	Requirements: []plugin.Requirement{{
		Name: "dmidecode", MinVersion: "3.0",
		Platforms: []string{"linux/amd64", "linux/arm64"},
		Apt:       "dmidecode", Dnf: "dmidecode",
	}},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 120,
}

// Plugin is the dmi plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new dmi plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "dmidecode system-manufacturer · system-product-name · production date"
}

func isPlaceholder(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	if low == "" {
		return true
	}
	for _, p := range []string{
		"to be filled by o.e.m.", "to be filled by oem", "default string", "unknown",
		"not specified", "system manufacturer", "system product name", "none",
		"n/a", "not available", "not present", "empty", "oem",
	} {
		if low == p || strings.Contains(low, p) {
			return true
		}
	}
	return false
}

func fieldMatches(actual, expected string) bool {
	expected = strings.TrimSpace(expected)
	if expected == "" {
		return true
	}
	a := strings.ToLower(strings.TrimSpace(actual))
	e := strings.ToLower(expected)
	return a == e || strings.Contains(a, e)
}

var datePatterns = []struct {
	re    *regexp.Regexp
	build func([]string) (int, int, int)
}{
	{regexp.MustCompile(`(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})`), func(m []string) (int, int, int) {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		return y, mo, d
	}},
	{regexp.MustCompile(`(\d{1,2})[-/.](\d{1,2})[-/.](\d{4})`), func(m []string) (int, int, int) {
		mo, _ := strconv.Atoi(m[1])
		d, _ := strconv.Atoi(m[2])
		y, _ := strconv.Atoi(m[3])
		return y, mo, d
	}},
	{regexp.MustCompile(`(\d{4})年(\d{1,2})月(\d{1,2})日`), func(m []string) (int, int, int) {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		return y, mo, d
	}},
	{regexp.MustCompile(`\b(20\d{2})(\d{2})(\d{2})\b`), func(m []string) (int, int, int) {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		return y, mo, d
	}},
}

func parseDateText(s string) (time.Time, bool) {
	for _, p := range datePatterns {
		for _, m := range p.re.FindAllStringSubmatch(s, -1) {
			y, mo, d := p.build(m)
			t := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
			if t.Year() == y && int(t.Month()) == mo && t.Day() == d {
				return t, true
			}
		}
	}
	// IPMI FRU textual format, e.g. "Mon Jan 1 00:00:00 2021".
	for _, layout := range []string{"Mon Jan 2 15:04:05 2006", "Mon Jan _2 15:04:05 2006", "Jan 2 2006", "Jan _2 2006"} {
		if t, err := time.ParseInLocation(layout, strings.TrimSpace(s), time.UTC); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func dateCandidates(dmiType1, dmiOEM string) []string {
	var out []string
	collect := func(text string, labeledOnly bool) {
		for _, l := range check.Lines(text) {
			low := strings.ToLower(l)
			kv := strings.SplitN(l, ":", 2)
			key := strings.ToLower(strings.TrimSpace(kv[0]))
			isLabel := strings.Contains(low, "mfg") || strings.Contains(low, "manufactur") ||
				strings.Contains(low, "production") || strings.Contains(low, "build date") ||
				strings.Contains(low, "produce date") || strings.Contains(low, "date code")
			if isLabel && len(kv) == 2 {
				out = append([]string{strings.TrimSpace(kv[1])}, out...)
				continue
			}
			if labeledOnly {
				continue
			}
			if len(kv) == 2 && (key == "sku number" || key == "version" || strings.HasPrefix(key, "string ")) {
				out = append(out, strings.TrimSpace(kv[1]))
			}
		}
	}
	collect(dmiType1, false)
	collect(dmiOEM, true)
	return out
}

func findProductionDate(dmiType1, dmiOEM, fru string) (string, string) {
	for _, c := range dateCandidates(dmiType1, dmiOEM) {
		if t, ok := parseDateText(c); ok {
			return t.Format("2006-01-02"), "dmi/oem: " + c
		}
	}
	for _, l := range check.Lines(fru) {
		low := strings.ToLower(l)
		if strings.Contains(low, "mfg date") || strings.Contains(low, "manufactur") || strings.Contains(low, "production date") {
			kv := strings.SplitN(l, ":", 2)
			if len(kv) == 2 {
				if t, ok := parseDateText(kv[1]); ok {
					return t.Format("2006-01-02"), "ipmi fru: " + strings.TrimSpace(l)
				}
			} else if t, ok := parseDateText(l); ok {
				return t.Format("2006-01-02"), "ipmi fru: " + strings.TrimSpace(l)
			}
		}
	}
	return "", ""
}

func ageYears(t, now time.Time) float64 {
	return now.Sub(t).Hours() / (24 * 365.25)
}

// Collect performs the three DMI checks.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	expectedManufacturer := check.StringOption(env.Options, "expectedManufacturer", "")
	expectedModel := check.StringOption(env.Options, "expectedModel", "")
	warnYears, err := check.IntOption(env.Options, "warnYears", 3)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("dmi: %w", err)
	}
	failYears, err := check.IntOption(env.Options, "failYears", 5)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("dmi: %w", err)
	}
	if warnYears < 0 || failYears < warnYears {
		return plugin.Data{}, fmt.Errorf("dmi: require 0 <= warnYears <= failYears (got %d, %d)", warnYears, failYears)
	}
	metrics := map[string]float64{}
	labels := map[string]string{}
	findings := make([]plugin.Finding, 0, 3)
	evidence := []string{}

	readSingle := func(key, metric string) (string, plugin.Finding) {
		res, rerr := check.Run(ctx, env, []string{"dmidecode", "-s", key}, false)
		if rerr != nil {
			return "", check.Error(metric, key+" readable", "dmidecode -s "+key+" failed: "+rerr.Error())
		}
		if res.ExitCode != 0 {
			return "", check.Error(metric, key+" readable", fmt.Sprintf("dmidecode -s %s exited %d: %s", key, res.ExitCode, check.FirstNonEmpty(res.Stderr)))
		}
		return strings.TrimSpace(res.Stdout), plugin.Finding{}
	}

	manufacturer, mErr := readSingle("system-manufacturer", "dmi_manufacturer")
	if mErr.Verdict != "" {
		findings = append(findings, mErr)
	} else {
		metrics["dmi_manufacturer_ok"] = 0
		msg := "system-manufacturer=" + nonEmpty(manufacturer)
		verdict := check.Pass("dmi_manufacturer", "non-empty manufacturer", msg)
		switch {
		case isPlaceholder(manufacturer):
			verdict = check.Warn("dmi_manufacturer", "non-empty manufacturer", msg+"; value is empty or placeholder")
		case !fieldMatches(manufacturer, expectedManufacturer):
			verdict = check.Warn("dmi_manufacturer", "manufacturer matches "+expectedManufacturer, msg+"; expected "+expectedManufacturer)
		default:
			metrics["dmi_manufacturer_ok"] = 1
		}
		findings = append(findings, verdict)
		labels["manufacturer"] = manufacturer
		evidence = append(evidence, "DMI system-manufacturer: "+nonEmpty(manufacturer))
	}

	model, moErr := readSingle("system-product-name", "dmi_model")
	if moErr.Verdict != "" {
		findings = append(findings, moErr)
	} else {
		metrics["dmi_model_ok"] = 0
		msg := "system-product-name=" + nonEmpty(model)
		verdict := check.Pass("dmi_model", "non-empty product name", msg)
		switch {
		case isPlaceholder(model):
			verdict = check.Warn("dmi_model", "non-empty product name", msg+"; value is empty or placeholder")
		case !fieldMatches(model, expectedModel):
			verdict = check.Warn("dmi_model", "model matches "+expectedModel, msg+"; expected "+expectedModel)
		default:
			metrics["dmi_model_ok"] = 1
		}
		findings = append(findings, verdict)
		labels["model"] = model
		evidence = append(evidence, "DMI system-product-name: "+nonEmpty(model))
	}

	// Production date: best effort from Type 1 / OEM strings, IPMI FRU fallback.
	type1, _ := runText(ctx, env, []string{"dmidecode", "-t", "1"})
	oem, _ := runText(ctx, env, []string{"dmidecode", "-t", "11"})
	fru, _ := runText(ctx, env, []string{"ipmitool", "fru", "print"})
	dateStr, source := findProductionDate(type1, oem, fru)
	if dateStr == "" {
		metrics["production_date_valid"] = 0
		findings = append(findings, check.Warn("production_date", "production date readable", "production date not found in DMI/OEM data or optional IPMI FRU; unable to determine server age"))
		evidence = append(evidence, "production date: unreadable/not found")
	} else {
		t, _ := time.ParseInLocation("2006-01-02", dateStr, time.UTC)
		now := time.Now().UTC()
		age := ageYears(t, now)
		metrics["production_date_valid"] = 1
		metrics["production_age_years"] = check.Round2(age)
		labels["production_date"] = dateStr
		switch {
		case t.After(now.Add(24 * time.Hour)):
			findings = append(findings, check.Warn("production_date", fmt.Sprintf("age <= %d years", warnYears), fmt.Sprintf("production date %s is in the future (%s)", dateStr, source)))
		case age > float64(failYears):
			findings = append(findings, check.NumFail("production_date", check.Round2(age), fmt.Sprintf("age <= %d years", failYears),
				fmt.Sprintf("production date %s (%s): age %.1f years > %d years", dateStr, source, age, failYears)))
		case age > float64(warnYears):
			findings = append(findings, check.NumWarn("production_date", check.Round2(age), fmt.Sprintf("age <= %d years", warnYears),
				fmt.Sprintf("production date %s (%s): age %.1f years > %d years", dateStr, source, age, warnYears)))
		default:
			findings = append(findings, check.NumPass("production_date", check.Round2(age), fmt.Sprintf("age <= %d years", warnYears),
				fmt.Sprintf("production date %s (%s): age %.1f years", dateStr, source, age)))
		}
		evidence = append(evidence, fmt.Sprintf("production date: %s (%s)", dateStr, source))
	}
	return plugin.Data{Metrics: metrics, Labels: labels, Findings: findings, Evidence: strings.Join(evidence, "\n")}, nil
}

func runText(ctx context.Context, env *plugin.Env, argv []string) (string, bool) {
	res, err := check.Run(ctx, env, argv, false)
	if err != nil || res.ExitCode != 0 {
		return "", false
	}
	return res.Stdout, true
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
