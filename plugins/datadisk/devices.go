package datadisk

import (
	"path"
	"regexp"
	"strings"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
)

// devicePattern is one compiled entry of the devices option. The entry is
// validated as an anchored Go regular expression and also kept as a shell
// glob (path.Match) so wildcard forms such as "/dev/nvme*n1" work as users
// expect instead of being read as a regex quantifier on the preceding "e".
type devicePattern struct {
	raw  string
	re   *regexp.Regexp
	glob string
}

func compileDevicePatterns(specs []string) ([]devicePattern, error) {
	out := make([]devicePattern, len(specs))
	for i, spec := range specs {
		trimmed := strings.TrimSpace(spec)
		re, err := regexp.Compile("^(?:" + trimmed + ")$")
		if err != nil {
			return nil, err
		}
		out[i] = devicePattern{raw: trimmed, re: re, glob: trimmed}
	}
	return out, nil
}

func baseName(p string) string {
	p = strings.TrimSpace(p)
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

// matchLiteralDevices mirrors check.FindByName but returns every matching
// flattened device (normally one). A spec matches when it equals a device's
// name or kernel name, or when it equals the bare base name of either.
func matchLiteralDevices(devs []check.BlockDevice, spec string) []check.BlockDevice {
	spec = strings.TrimSpace(spec)
	base := baseName(spec)
	var out []check.BlockDevice
	for _, d := range check.FlattenDevices(devs) {
		for _, n := range []string{d.Name, d.KName} {
			if n == "" {
				continue
			}
			if n == spec || n == base || baseName(n) == base {
				out = append(out, d)
				break
			}
		}
	}
	return out
}

// regexCandidateDisks returns the non-system physical disks available to
// regex selection. Regex patterns never expand to the system/root disk,
// swap-only disks, virtual block devices or partitions; literal entries keep
// the existing exact lookup semantics.
func regexCandidateDisks(devs []check.BlockDevice, rootDiskName string) []check.BlockDevice {
	var out []check.BlockDevice
	for _, d := range devs {
		if isVirtualDisk(d) || swapOnly(d) {
			continue
		}
		if rootDiskName != "" && pathOf(d) == rootDiskName {
			continue
		}
		out = append(out, d)
	}
	return out
}

// matchPatternDevices returns candidate disks whose full path, kernel name or
// bare name matches the entry as an anchored regex or as a shell glob. Bare
// patterns such as "sd[a-z]" therefore match base names; "/dev/..." patterns
// match full device paths. Supporting glob matching in addition to regex is
// what makes "/dev/nvme*n1" behave like the wildcard users write in shell.
func matchPatternDevices(devs []check.BlockDevice, pat devicePattern) []check.BlockDevice {
	var out []check.BlockDevice
	for _, d := range devs {
		candidates := []string{d.Name, d.KName, pathOf(d)}
		if d.Name != "" {
			candidates = append(candidates, baseName(d.Name))
		}
		if d.KName != "" {
			candidates = append(candidates, baseName(d.KName))
		}
		matched := false
		for _, c := range candidates {
			if c == "" {
				continue
			}
			if pat.re.MatchString(c) {
				matched = true
				break
			}
			if ok, err := path.Match(pat.glob, c); err == nil && ok {
				matched = true
				break
			}
		}
		if matched {
			out = append(out, d)
		}
	}
	return out
}

func isRegexSpec(spec string) bool {
	return regexp.QuoteMeta(spec) != spec
}
