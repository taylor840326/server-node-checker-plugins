// Package iperf2 implements the Ethernet full-mesh throughput check. The
// runner centrally orchestrates the plan (servers on every node, then one
// directed client test at a time); this plugin provides the server/client
// operations and converts iperf's SUM bandwidth against the initiator NIC's
// ethtool negotiated speed.
package iperf2

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/taylor840326/server-node-checker/pkg/criteria"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the iperf2 plugin.
var Descriptor = plugin.Descriptor{
	Name:        "iperf2",
	Category:    "network",
	Version:     "2.0.0",
	Description: "Ethernet full-mesh throughput check using iperf2 and ethtool",
	Checks:      []string{"iperf2"},
	Pairwise:    true,
	Requirements: []plugin.Requirement{
		{Name: "iperf", MinVersion: "2.1.0", Platforms: []string{"linux/amd64", "linux/arm64"}, Apt: "iperf", Dnf: "iperf"},
		{Name: "ethtool", MinVersion: "1.0", Platforms: []string{"linux/amd64", "linux/arm64"}, Apt: "ethtool", Dnf: "ethtool"},
	},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 40,
}

// Plugin is the iperf2 full-mesh throughput plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new iperf2 plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Collect is not used for pairwise checks: the runner calls PlanPairwise,
// Serve (server mode) and Client (client mode) instead. Keep an explicit
// error for accidental legacy invocations.
func (p *Plugin) Collect(context.Context, *plugin.Env) (plugin.Data, error) {
	return plugin.Data{}, fmt.Errorf("iperf2 is a pairwise check; run it through the snc runner")
}

// Analyze reports one finding per non-PASS node pair/direction.
func (p *Plugin) Analyze(ctx context.Context, data plugin.Data, c criteria.Criteria) ([]plugin.Finding, error) {
	if len(data.Pairs) > 0 {
		return plugin.FindingsFromPairs(data.Pairs), nil
	}
	return p.Base.Analyze(ctx, data, c)
}

// Describe renders the planned method line.
func (p *Plugin) Describe(options map[string]any, _ time.Duration) string {
	nics := optionNics(options)
	nicLabel := strings.Join(nics, ",")
	pairMode := strings.TrimSpace(plugin.OptionString(options, "pairMode"))
	if pairMode == "" {
		pairMode = "same-device"
	}
	if nicLabel == "" {
		if pairMode == "cross-device" {
			nicLabel = "all configured NICs"
		} else {
			nicLabel = "nics"
		}
	}
	port := optionInt(options, "port", 5001)
	streams := optionInt(options, "streams", 32)
	return fmt.Sprintf("iperf -i1 -s · pairMode %s · serial pairs · -R · %s · port %d · -P %d",
		pairMode, nicLabel, port, streams)
}

func optionNics(options map[string]any) []string {
	raw, ok := options["nics"]
	if !ok || raw == nil {
		return nil
	}
	rv := reflect.ValueOf(raw)
	if rv.Kind() != reflect.Map {
		return nil
	}
	names := map[string]bool{}
	for _, nodeKey := range rv.MapKeys() {
		nodeValue := rv.MapIndex(nodeKey)
		for nodeValue.IsValid() && (nodeValue.Kind() == reflect.Interface || nodeValue.Kind() == reflect.Pointer) {
			if nodeValue.IsNil() {
				nodeValue = reflect.Value{}
				break
			}
			nodeValue = nodeValue.Elem()
		}
		if !nodeValue.IsValid() || nodeValue.Kind() != reflect.Map {
			continue
		}
		for _, nicKey := range nodeValue.MapKeys() {
			name := strings.TrimSpace(fmt.Sprint(nicKey.Interface()))
			if name != "" {
				names[name] = true
			}
		}
	}
	out := make([]string, 0, len(names))
	for name := range names {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func optionInt(options map[string]any, key string, def int) int {
	v, ok, err := plugin.OptionInt(options, key)
	if err != nil || !ok || v <= 0 {
		return def
	}
	return v
}

// Serve starts `iperf -i1 -s` on the node and keeps it alive until ctx is
// canceled. It announces readiness only after iperf reports that it is
// listening; a busy port or an early exit is returned as an error.
func (p *Plugin) Serve(ctx context.Context, env *plugin.Env) error {
	port := optionInt(env.Options, "port", 5001)
	args := []string{"iperf", "-i1", "-s", "-p", strconv.Itoa(port)}

	var (
		mu        sync.Mutex
		lastLines []string
		once      sync.Once
	)
	readyCh := make(chan struct{})
	failCh := make(chan error, 1)
	last := func() string {
		mu.Lock()
		defer mu.Unlock()
		return strings.Join(lastLines, " | ")
	}
	record := func(line string) {
		mu.Lock()
		lastLines = append(lastLines, line)
		if len(lastLines) > 20 {
			lastLines = lastLines[len(lastLines)-20:]
		}
		mu.Unlock()
	}
	onLine := func(line string) {
		line = strings.TrimSpace(line)
		if line == "" {
			return
		}
		record(line)
		lower := strings.ToLower(line)
		if strings.Contains(lower, "listening") {
			once.Do(func() {
				if env.Ready != nil {
					env.Ready()
				}
				close(readyCh)
			})
		}
		if strings.Contains(lower, "server is busy") ||
			strings.Contains(lower, "address already in use") ||
			strings.Contains(lower, "bind failed") ||
			strings.Contains(lower, "failed to bind") {
			msg := fmt.Sprintf("iperf2 server port %d is already in use or failed to bind: %s", port, line)
			select {
			case failCh <- errors.New(msg):
			default:
			}
		}
	}

	h, err := env.Exec.Start(ctx, args, node.RunOptions{}, onLine)
	if err != nil {
		return fmt.Errorf("start iperf2 server on port %d: %w", port, err)
	}
	waitCh := make(chan node.Result, 1)
	go func() { waitCh <- h.Wait() }()
	stopAndWait := func() {
		_ = h.Stop()
		select {
		case <-waitCh:
		case <-time.After(3 * time.Second):
		}
	}

	select {
	case <-readyCh:
	case err := <-failCh:
		stopAndWait()
		return err
	case res := <-waitCh:
		return fmt.Errorf("iperf2 server exited %d before ready on port %d: %s", res.ExitCode, port, last())
	case <-ctx.Done():
		stopAndWait()
		return nil
	}

	select {
	case <-ctx.Done():
		stopAndWait()
		return nil
	case err := <-failCh:
		stopAndWait()
		return err
	case res := <-waitCh:
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("iperf2 server exited %d on port %d: %s", res.ExitCode, port, last())
	}
}

// Client runs one directed iperf2 test on env's node (the client node) and
// returns a PairResult with the SUM bandwidth and utilization against the
// initiator node's negotiated ethtool speed.
func (p *Plugin) Client(ctx context.Context, env *plugin.Env, test plugin.PairTest) (plugin.Data, error) {
	if strings.TrimSpace(test.NIC) == "" {
		return plugin.Data{}, fmt.Errorf("iperf2 client: pair test has empty NIC")
	}
	if test.ServerAddress == "" {
		return plugin.Data{}, fmt.Errorf("iperf2 client: pair test has no server address")
	}
	port := test.Port
	if port <= 0 {
		port = optionInt(env.Options, "port", 5001)
	}
	streams := test.Streams
	if streams <= 0 {
		streams = optionInt(env.Options, "streams", 32)
	}
	dur := test.DurationSec
	if dur <= 0 {
		dur = int(env.Duration / time.Second)
		if env.Duration%time.Second != 0 {
			dur++
		}
	}
	if dur < 1 {
		dur = 1
	}
	threshold := thresholdOrDefault(env.Options)

	// Resolve the baseline (initiator NIC negotiated speed). The runner
	// supplies it for every valid direction (including reverse, where the
	// initiator is the server node); fall back to a local ethtool probe when
	// the client itself is the initiator.
	baseline := test.BaselineMbps
	if baseline <= 0 {
		if override, ok, oerr := plugin.BaselineOverride(env.Options, test.NIC); oerr != nil {
			return skipData(test, fmt.Sprintf("baselineMbps: %v", oerr), threshold), nil
		} else if ok {
			baseline = override
		}
	}
	if baseline <= 0 {
		if test.BaselineNote != "" {
			return skipData(test, test.BaselineNote, threshold), nil
		}
		if test.Reverse {
			note := fmt.Sprintf("ethtool: baseline speed for initiator node %s %s was not provided (retest required)", test.Source(), test.NIC)
			return skipData(test, note, threshold), nil
		}
		mbps, note := plugin.ProbeEthtoolSpeed(ctx, env.Exec, test.Source(), test.NIC, 10*time.Second)
		if note != "" || mbps <= 0 {
			if note == "" {
				note = fmt.Sprintf("ethtool: no valid Speed on %s %s", test.Source(), test.NIC)
			}
			if !strings.Contains(strings.ToLower(note), "retest") {
				note += " (retest required)"
			}
			return skipData(test, note, threshold), nil
		}
		baseline = mbps
	}

	args := []string{
		"iperf", "-c", test.ServerAddress, "-B", test.ClientAddress,
		"-i", "1", "-t", strconv.Itoa(dur), "-P", strconv.Itoa(streams),
		"-p", strconv.Itoa(port), "-f", "m",
	}
	if test.Reverse {
		args = append(args, "-R")
	}
	res, err := env.Exec.Run(ctx, args, node.RunOptions{Timeout: time.Duration(dur)*time.Second + 30*time.Second})
	if err != nil {
		return plugin.Data{}, fmt.Errorf("iperf2 client on %s: %w", test.Client, err)
	}
	if res.ExitCode != 0 {
		msg := strings.TrimSpace(res.Stderr)
		if msg == "" {
			msg = tailOutput(res.Stdout)
		}
		if msg == "" {
			msg = fmt.Sprintf("exit %d", res.ExitCode)
		}
		return plugin.Data{}, fmt.Errorf("iperf2 client on %s exited %d: %s", test.Client, res.ExitCode, msg)
	}
	sumMbps, err := ParseIperfSumMbps(res.Stdout)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("iperf2 client on %s: %w", test.Client, err)
	}
	util := sumMbps / baseline * 100
	verdict := plugin.Fail
	note := fmt.Sprintf("below %.0f%% target", threshold)
	if util+1e-9 >= threshold {
		verdict = plugin.Pass
		note = ""
	}
	pr := plugin.PairResult{
		NIC: test.NIC, ClientNIC: firstNIC(test.ClientNIC, test.NIC), ServerNIC: firstNIC(test.ServerNIC, test.NIC),
		From: test.Source(), To: test.Target(), Reverse: test.Reverse,
		Client: test.Client, Server: test.Server,
		SumMbps: sumMbps, BaselineMbps: baseline, UtilizationPercent: util,
		ThresholdPercent: threshold, Verdict: verdict, Note: note,
	}
	return plugin.Data{
		Pairs: []plugin.PairResult{pr},
		Metrics: map[string]float64{
			"sum_mbps": sumMbps, "baseline_mbps": baseline, "utilization_percent": util,
		},
		Labels: map[string]string{"verdict": string(verdict)},
	}, nil
}

func thresholdOrDefault(options map[string]any) float64 {
	for _, key := range []string{"thresholdPercent", "threshold"} {
		if v, ok, err := plugin.OptionFloat(options, key); err == nil && ok && v > 0 && v <= 100 {
			return v
		}
	}
	return 90
}

func skipData(test plugin.PairTest, note string, threshold float64) plugin.Data {
	pr := plugin.PairResult{
		NIC: test.NIC, ClientNIC: firstNIC(test.ClientNIC, test.NIC), ServerNIC: firstNIC(test.ServerNIC, test.NIC),
		From: test.Source(), To: test.Target(), Reverse: test.Reverse,
		Client: test.Client, Server: test.Server,
		ThresholdPercent: threshold, Verdict: plugin.Skip, Note: note,
	}
	return plugin.Data{
		Pairs:  []plugin.PairResult{pr},
		Labels: map[string]string{"verdict": string(plugin.Skip)},
	}
}

func firstNIC(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var bandwidthRe = regexp.MustCompile(`(?i)([0-9]+(?:\.[0-9]+)?)\s*([KMG]?)bits/sec`)

// ParseIperfSumMbps extracts the final aggregate bandwidth from iperf2
// client output. iperf prints interval lines and a final summary; the last
// `bits/sec` value on a `[SUM]` line is the total across all streams. For a
// single-stream run (no SUM line) the last rate is that stream's total.
func ParseIperfSumMbps(stdout string) (float64, error) {
	matches := bandwidthRe.FindAllStringSubmatch(stdout, -1)
	if len(matches) == 0 {
		return 0, fmt.Errorf("cannot parse iperf2 SUM bandwidth from output: %s", tailOutput(stdout))
	}
	m := matches[len(matches)-1]
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("invalid iperf2 SUM bandwidth %q", m[1])
	}
	switch strings.ToUpper(m[2]) {
	case "G":
		v *= 1000
	case "K":
		v /= 1000
	case "M", "":
		if m[2] == "" {
			v /= 1e6
		}
	}
	return v, nil
}

func tailOutput(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > 4 {
		lines = lines[len(lines)-4:]
	}
	out := strings.Join(lines, " | ")
	if len(out) > 400 {
		out = out[len(out)-400:]
	}
	return strings.TrimSpace(out)
}
