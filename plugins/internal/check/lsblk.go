package check

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// BlockDevice is one node in `lsblk -J` output.
type BlockDevice struct {
	Name       string        `json:"name"`
	KName      string        `json:"kname"`
	Size       int64         `json:"size"`
	Type       string        `json:"type"`
	Mountpoint *string       `json:"mountpoint"`
	RO         flexBool      `json:"ro"`
	FSType     *string       `json:"fstype"`
	Model      string        `json:"model"`
	Serial     string        `json:"serial"`
	PKName     string        `json:"pkname"`
	ROTA       flexBool      `json:"rota"`
	LogSec     int64         `json:"log_sec"`
	PhySec     int64         `json:"phy_sec"`
	Children   []BlockDevice `json:"children"`
}

type flexBool bool

func (b *flexBool) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" || s == "" {
		*b = false
		return nil
	}
	if strings.HasPrefix(s, "\"") {
		var str string
		if err := json.Unmarshal(data, &str); err == nil {
			*b = flexBool(str == "1" || strings.EqualFold(str, "true") || strings.EqualFold(str, "yes"))
			return nil
		}
	}
	if n, err := strconv.Atoi(s); err == nil {
		*b = n != 0
		return nil
	}
	var v bool
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*b = flexBool(v)
	return nil
}

func (b flexBool) Bool() bool { return bool(b) }

// ListBlockDevices runs `lsblk -J` and returns the top-level block devices.
func ListBlockDevices(ctx context.Context, env *plugin.Env) ([]BlockDevice, error) {
	argv := []string{"lsblk", "-J", "-b", "-p", "-o", "NAME,KNAME,SIZE,TYPE,MOUNTPOINT,RO,FSTYPE,MODEL,SERIAL,PKNAME,ROTA,LOG-SEC,PHY-SEC"}
	res, err := Run(ctx, env, argv, false)
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("lsblk exited %d: %s", res.ExitCode, FirstNonEmpty(res.Stderr))
	}
	var doc struct {
		BlockDevices []BlockDevice `json:"blockdevices"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &doc); err != nil {
		return nil, fmt.Errorf("parse lsblk JSON: %w", err)
	}
	return doc.BlockDevices, nil
}

// FlattenDevices returns every node (top-level and children) depth-first.
func FlattenDevices(devs []BlockDevice) []BlockDevice {
	out := make([]BlockDevice, 0, len(devs))
	var walk func([]BlockDevice)
	walk = func(in []BlockDevice) {
		for _, d := range in {
			out = append(out, d)
			if len(d.Children) > 0 {
				walk(d.Children)
			}
		}
	}
	walk(devs)
	return out
}

// DeviceMountpoint returns the mountpoint of a device, if any.
func DeviceMountpoint(d BlockDevice) string {
	if d.Mountpoint == nil {
		return ""
	}
	return strings.TrimSpace(*d.Mountpoint)
}

// FindByMountpoint finds the first block device mounted at mountpoint.
func FindByMountpoint(devs []BlockDevice, mountpoint string) (BlockDevice, bool) {
	for _, d := range FlattenDevices(devs) {
		if DeviceMountpoint(d) == mountpoint {
			return d, true
		}
	}
	return BlockDevice{}, false
}

// FindByName finds a block device by full path, kernel path, or bare name.
func FindByName(devs []BlockDevice, name string) (BlockDevice, bool) {
	name = strings.TrimSpace(name)
	base := pathBase(name)
	for _, d := range FlattenDevices(devs) {
		if d.Name == name || d.KName == name || d.Name == base || d.KName == base || pathBase(d.Name) == base {
			return d, true
		}
	}
	return BlockDevice{}, false
}

// ParentDisk walks the device tree and returns the top-level physical disk for
// a block device (or the device itself when it is already a disk).
func ParentDisk(devs []BlockDevice, dev BlockDevice) (BlockDevice, bool) {
	flat := FlattenDevices(devs)
	target := dev.Name
	if target == "" {
		target = dev.KName
	}
	if pathBase(target) == "dm-" || strings.HasPrefix(dev.Type, "lvm") {
		// LVM devices are children of a partition/LV tree; walk up via PKName.
	}
	// First walk via PKName when available.
	cur := dev
	seen := map[string]bool{}
	for steps := 0; steps < 16; steps++ {
		if cur.Type == "disk" {
			return cur, true
		}
		pk := strings.TrimSpace(cur.PKName)
		if pk == "" {
			break
		}
		key := pk
		if seen[key] {
			break
		}
		seen[key] = true
		next, ok := FindByName(flat, pk)
		if !ok {
			break
		}
		cur = next
	}
	// Fallback: find the top-level disk whose child subtree contains dev.
	for _, top := range devs {
		if top.Type != "disk" {
			continue
		}
		for _, child := range FlattenDevices(top.Children) {
			if child.Name == target || (target != "" && child.KName == target) {
				return top, true
			}
		}
	}
	if dev.Type == "disk" {
		return dev, true
	}
	return BlockDevice{}, false
}

// FindMountpointsUnder returns mountpoints mounted anywhere under disk.
func FindMountpointsUnder(disk BlockDevice) []string {
	var out []string
	if mp := DeviceMountpoint(disk); mp != "" {
		out = append(out, mp)
	}
	for _, d := range FlattenDevices(disk.Children) {
		if mp := DeviceMountpoint(d); mp != "" {
			out = append(out, mp)
		}
	}
	return out
}

func pathBase(p string) string {
	p = strings.TrimSpace(p)
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

// Usage holds one `df -P -B1` record.
type Usage struct {
	Filesystem string
	SizeBytes  int64
	UsedBytes  int64
	AvailBytes int64
	UsePercent int
	Mountpoint string
}

// ParseDF parses `df -P -B1 <mountpoint>` output.
func ParseDF(out string) (Usage, bool) {
	lines := Lines(out)
	if len(lines) < 2 {
		return Usage{}, false
	}
	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) < 6 {
		return Usage{}, false
	}
	size, err1 := strconv.ParseInt(fields[1], 10, 64)
	used, err2 := strconv.ParseInt(fields[2], 10, 64)
	avail, err3 := strconv.ParseInt(fields[3], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return Usage{}, false
	}
	pct, err := strconv.Atoi(strings.TrimSuffix(fields[4], "%"))
	if err != nil {
		pct = -1
	}
	return Usage{
		Filesystem: fields[0],
		SizeBytes:  size,
		UsedBytes:  used,
		AvailBytes: avail,
		UsePercent: pct,
		Mountpoint: strings.Join(fields[5:], " "),
	}, true
}

// MountUsage runs `df -P -B1 <mountpoint>` and parses it.
func MountUsage(ctx context.Context, env *plugin.Env, mountpoint string) (Usage, string, error) {
	res, err := Run(ctx, env, []string{"df", "-P", "-B1", mountpoint}, false)
	if err != nil {
		return Usage{}, "", err
	}
	if res.ExitCode != 0 {
		return Usage{}, strings.TrimSpace(res.Stderr), fmt.Errorf("df exited %d: %s", res.ExitCode, FirstNonEmpty(res.Stderr))
	}
	u, ok := ParseDF(res.Stdout)
	if !ok {
		return Usage{}, "", fmt.Errorf("cannot parse df output: %s", FirstNonEmpty(res.Stdout))
	}
	return u, "", nil
}

// MountOptions runs `findmnt -n -o OPTIONS <mountpoint>` and returns the options.
func MountOptions(ctx context.Context, env *plugin.Env, mountpoint string) (string, error) {
	res, err := Run(ctx, env, []string{"findmnt", "-n", "-o", "OPTIONS", "--target", mountpoint}, false)
	if err != nil {
		return "", err
	}
	if res.ExitCode != 0 {
		return strings.TrimSpace(res.Stderr), fmt.Errorf("findmnt exited %d: %s", res.ExitCode, FirstNonEmpty(res.Stderr))
	}
	return strings.TrimSpace(res.Stdout), nil
}

// FindmntSource locates the source device for a mountpoint.
func FindmntSource(ctx context.Context, env *plugin.Env, mountpoint string) (string, error) {
	res, err := Run(ctx, env, []string{"findmnt", "-n", "-o", "SOURCE", "-T", mountpoint}, false)
	if err != nil {
		return "", err
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("findmnt exited %d: %s", res.ExitCode, FirstNonEmpty(res.Stderr))
	}
	return strings.TrimSpace(res.Stdout), nil
}

// GiB converts bytes to GiB.
func GiB(bytes int64) float64 { return float64(bytes) / (1024 * 1024 * 1024) }
