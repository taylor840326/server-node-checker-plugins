package iperf2

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

type fakeExec struct {
	runFn     func(argv []string) (node.Result, error)
	lines     []string
	exitCode  int
	duration  time.Duration
	startErr  error
	runArgv   []string
	runOpts   node.RunOptions
	startArgv []string
	startOpts node.RunOptions
	hold      bool
}

func (f *fakeExec) Name() string { return "fake" }
func (f *fakeExec) Run(ctx context.Context, argv []string, opts node.RunOptions) (node.Result, error) {
	f.runArgv, f.runOpts = argv, opts
	if f.runFn != nil {
		return f.runFn(argv)
	}
	return node.Result{}, nil
}
func (f *fakeExec) Start(ctx context.Context, argv []string, opts node.RunOptions, onLine func(string)) (node.Handle, error) {
	f.startArgv, f.startOpts = argv, opts
	if f.startErr != nil {
		return nil, f.startErr
	}
	for _, l := range f.lines {
		onLine(l)
	}
	h := &fakeHandle{exitCode: f.exitCode, duration: f.duration}
	if f.hold {
		h.stopCh = make(chan struct{})
		h.held = true
	}
	return h, nil
}
func (f *fakeExec) Copy(ctx context.Context, localPath, remotePath string, mode fs.FileMode) error {
	return nil
}
func (f *fakeExec) Close() error { return nil }

type fakeHandle struct {
	exitCode int
	duration time.Duration
	stopped  bool
	held     bool
	stopCh   chan struct{}
	stopOnce sync.Once
}

func (h *fakeHandle) Wait() node.Result {
	if h.held {
		<-h.stopCh
		return node.Result{ExitCode: 0, Duration: h.duration}
	}
	return node.Result{ExitCode: h.exitCode, Duration: h.duration}
}
func (h *fakeHandle) Stop() error {
	h.stopped = true
	if h.stopCh != nil {
		h.stopOnce.Do(func() { close(h.stopCh) })
	}
	return nil
}

func TestParseIperfSumMbps(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want float64
	}{
		{
			name: "multi stream SUM uses final line",
			out: "[  4]  0.00-1.00 sec   120 MBytes   1.00 Gbits/sec\n" +
				"[SUM]  0.00-1.00 sec  1.20 GBytes  10.3 Gbits/sec\n" +
				"[SUM]  0.00-5.00 sec  5.50 GBytes  9.45 Gbits/sec  sender\n" +
				"[SUM]  0.00-5.00 sec  5.49 GBytes  9.43 Gbits/sec  receiver\n",
			want: 9430,
		},
		{
			name: "Mbits",
			out:  "[SUM]  0.00-5.00 sec  5.50 GBytes  9450 Mbits/sec\n",
			want: 9450,
		},
		{
			name: "Kbits",
			out:  "[SUM]  0.00-5.00 sec  1.2 MBytes  900 Kbits/sec\n",
			want: 0.9,
		},
		{
			name: "single stream no SUM",
			out:  "[  4]  0.00-5.00 sec  5.50 GBytes  9.45 Gbits/sec\n[  4]  0.00-5.00 sec  5.49 GBytes  9.43 Gbits/sec\n",
			want: 9430,
		},
	}
	for _, tc := range cases {
		got, err := ParseIperfSumMbps(tc.out)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got < tc.want-1e-6 || got > tc.want+1e-6 {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	for _, bad := range []string{"", "no bandwidth here", "[SUM] 0.00-1.00 sec 0.00 bits/sec"} {
		if _, err := ParseIperfSumMbps(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestDescribe(t *testing.T) {
	got := New().(plugin.Describer).Describe(nil, time.Minute)
	if !strings.Contains(got, "iperf -i1 -s") || !strings.Contains(got, "nics") || !strings.Contains(got, "port 5001") || !strings.Contains(got, "-P 32") {
		t.Errorf("Describe = %q", got)
	}
	got = New().(plugin.Describer).Describe(map[string]any{
		"nics": map[string]any{
			"snc-01": map[string]any{"eth1": "10.25.8.11", "eth0": "10.24.8.11"},
			"snc-02": map[string]any{"eth0": "10.24.8.12", "eth1": "10.25.8.12"},
		},
		"port": 5201, "streams": 8,
	}, time.Minute)
	if !strings.Contains(got, "eth0,eth1") || !strings.Contains(got, "port 5201") || !strings.Contains(got, "-P 8") {
		t.Errorf("Describe options = %q", got)
	}
	got = New().(plugin.Describer).Describe(map[string]any{"pairMode": "cross-device"}, time.Minute)
	if !strings.Contains(got, "pairMode cross-device") || !strings.Contains(got, "all configured NICs") {
		t.Errorf("Describe cross-device = %q", got)
	}
}

func TestClientCrossDeviceNICsAndBaselineOverride(t *testing.T) {
	f := &fakeExec{runFn: func(argv []string) (node.Result, error) {
		if len(argv) > 0 && argv[0] == "ethtool" {
			return node.Result{ExitCode: 1, Stderr: "should not probe"}, nil
		}
		return node.Result{ExitCode: 0, Stdout: "[SUM]  0.00-5.00 sec  9.50 GBytes  24.0 Gbits/sec  receiver\n"}, nil
	}}
	test := plugin.PairTest{
		Index: 1, Total: 4, NIC: "bond0", ClientNIC: "bond0", ServerNIC: "eth1.3100",
		Client: "snc-01", Server: "snc-02",
		ClientAddress: "10.24.8.11", ServerAddress: "192.168.31.12",
		Port: 5001, Streams: 32, DurationSec: 5,
	}
	data, err := New().(plugin.PairClientPlugin).Client(context.Background(), &plugin.Env{
		Exec:    f,
		Options: map[string]any{"threshold": 90.0, "baselineMbps": map[string]any{"bond0": 25000}},
	}, test)
	if err != nil {
		t.Fatalf("Client: %v", err)
	}
	pr := data.Pairs[0]
	if pr.Verdict != plugin.Pass || pr.BaselineMbps != 25000 || pr.ClientNIC != "bond0" || pr.ServerNIC != "eth1.3100" {
		t.Errorf("pair = %+v", pr)
	}
	cmd := strings.Join(f.runArgv, " ")
	if !strings.Contains(cmd, "iperf -c 192.168.31.12 -B 10.24.8.11") || !strings.Contains(cmd, "-t 5 -P 32 -p 5001") {
		t.Errorf("command = %q", cmd)
	}
}

func TestClientVLANBaselineFallsBackToParent(t *testing.T) {
	var ethtoolCalls []string
	f := &fakeExec{runFn: func(argv []string) (node.Result, error) {
		if len(argv) > 0 && argv[0] == "ethtool" {
			ethtoolCalls = append(ethtoolCalls, argv[1])
			if argv[1] == "eth1.3100" {
				return node.Result{ExitCode: 1, Stderr: "Cannot get device settings"}, nil
			}
			if argv[1] == "eth1" {
				return node.Result{ExitCode: 0, Stdout: "Settings for eth1:\n\tSpeed: 10000Mb/s\n\tDuplex: Full\n"}, nil
			}
		}
		return node.Result{ExitCode: 0, Stdout: "[SUM]  0.00-5.00 sec  5.50 GBytes  9.45 Gbits/sec  receiver\n"}, nil
	}}
	test := plugin.PairTest{NIC: "eth1.3100", Client: "a", Server: "b", ClientAddress: "10.0.0.1", ServerAddress: "10.0.0.2", Port: 5001, Streams: 32, DurationSec: 5}
	data, err := New().(plugin.PairClientPlugin).Client(context.Background(), &plugin.Env{Exec: f}, test)
	if err != nil {
		t.Fatal(err)
	}
	if data.Pairs[0].Verdict != plugin.Pass || data.Pairs[0].BaselineMbps != 10000 {
		t.Errorf("pair = %+v", data.Pairs[0])
	}
	if strings.Join(ethtoolCalls, ",") != "eth1.3100,eth1" {
		t.Errorf("ethtool calls = %v", ethtoolCalls)
	}
}

func TestClientForwardPass(t *testing.T) {
	f := &fakeExec{runFn: func(argv []string) (node.Result, error) {
		return node.Result{ExitCode: 0, Stdout: "[SUM]  0.00-5.00 sec  5.50 GBytes  9.45 Gbits/sec  sender\n[SUM]  0.00-5.00 sec  5.49 GBytes  9.43 Gbits/sec  receiver\n"}, nil
	}}
	test := plugin.PairTest{
		Index: 1, Total: 2, NIC: "eth0", Client: "snc-01", Server: "snc-02",
		ClientAddress: "10.24.8.11", ServerAddress: "10.24.8.12",
		Port: 5001, Streams: 32, DurationSec: 5, BaselineMbps: 10000,
	}
	data, err := New().(plugin.PairClientPlugin).Client(context.Background(), &plugin.Env{Exec: f, Options: map[string]any{"threshold": 90.0}}, test)
	if err != nil {
		t.Fatalf("Client: %v", err)
	}
	if len(data.Pairs) != 1 {
		t.Fatalf("pairs = %+v", data.Pairs)
	}
	pr := data.Pairs[0]
	if pr.Verdict != plugin.Pass || pr.SumMbps != 9430 || pr.UtilizationPercent < 94 || pr.UtilizationPercent > 95 {
		t.Errorf("pair = %+v", pr)
	}
	cmd := strings.Join(f.runArgv, " ")
	for _, want := range []string{"iperf -c 10.24.8.12", "-B 10.24.8.11", "-i 1", "-t 5", "-P 32", "-p 5001", "-f m"} {
		if !strings.Contains(cmd, want) {
			t.Errorf("command %q missing %q", cmd, want)
		}
	}
	if strings.Contains(cmd, " -R") {
		t.Errorf("forward command unexpectedly has -R: %q", cmd)
	}
}

func TestClientReverseBelowTargetAndExactThreshold(t *testing.T) {
	mk := func(gbits string) *fakeExec {
		return &fakeExec{runFn: func(argv []string) (node.Result, error) {
			return node.Result{ExitCode: 0, Stdout: "[SUM]  0.00-5.00 sec  5.50 GBytes  " + gbits + " Gbits/sec  sender\n"}, nil
		}}
	}
	test := plugin.PairTest{
		Index: 2, Total: 2, NIC: "eth0", Client: "snc-02", Server: "snc-01",
		ClientAddress: "10.24.8.12", ServerAddress: "10.24.8.11",
		Port: 5001, Streams: 32, DurationSec: 5, Reverse: true, BaselineMbps: 10000,
	}
	// exactly 90% must PASS
	data, err := New().(plugin.PairClientPlugin).Client(context.Background(), &plugin.Env{Exec: mk("9.00"), Options: map[string]any{"threshold": 90.0}}, test)
	if err != nil {
		t.Fatal(err)
	}
	if data.Pairs[0].Verdict != plugin.Pass {
		t.Errorf("exactly 90%% should PASS: %+v", data.Pairs[0])
	}
	// 81.2% fails and notes the target
	f := mk("8.12")
	data, err = New().(plugin.PairClientPlugin).Client(context.Background(), &plugin.Env{Exec: f, Options: map[string]any{"threshold": 90.0}}, test)
	if err != nil {
		t.Fatal(err)
	}
	if data.Pairs[0].Verdict != plugin.Fail || !strings.Contains(data.Pairs[0].Note, "below 90% target") {
		t.Errorf("pair = %+v", data.Pairs[0])
	}
	if !strings.Contains(strings.Join(f.runArgv, " "), " -R") {
		t.Errorf("reverse command missing -R: %v", f.runArgv)
	}
}

func TestClientEThtoolInvalidSkips(t *testing.T) {
	f := &fakeExec{runFn: func(argv []string) (node.Result, error) {
		if len(argv) > 0 && argv[0] == "ethtool" {
			return node.Result{ExitCode: 0, Stdout: "Settings for eth0:\n\tSpeed: Unknown!\n\tDuplex: Unknown\n"}, nil
		}
		return node.Result{}, errors.New("should not run iperf")
	}}
	test := plugin.PairTest{
		NIC: "eth0", Client: "snc-01", Server: "snc-02",
		ClientAddress: "10.24.8.11", ServerAddress: "10.24.8.12",
		Port: 5001, Streams: 32, DurationSec: 5,
	}
	data, err := New().(plugin.PairClientPlugin).Client(context.Background(), &plugin.Env{Exec: f}, test)
	if err != nil {
		t.Fatal(err)
	}
	pr := data.Pairs[0]
	if pr.Verdict != plugin.Skip || !strings.Contains(strings.ToLower(pr.Note), "no valid speed") || !strings.Contains(strings.ToLower(pr.Note), "retest") {
		t.Errorf("pair = %+v", pr)
	}
	if len(f.runArgv) > 0 && f.runArgv[0] == "iperf" {
		t.Errorf("iperf should not run when ethtool speed is invalid")
	}
}

func TestClientReverseMissingBaselineSkips(t *testing.T) {
	f := &fakeExec{}
	test := plugin.PairTest{
		NIC: "eth0", Client: "snc-02", Server: "snc-01", Reverse: true,
		ClientAddress: "10.24.8.12", ServerAddress: "10.24.8.11",
	}
	data, err := New().(plugin.PairClientPlugin).Client(context.Background(), &plugin.Env{Exec: f}, test)
	if err != nil {
		t.Fatal(err)
	}
	if data.Pairs[0].Verdict != plugin.Skip || !strings.Contains(data.Pairs[0].Note, "retest required") {
		t.Errorf("pair = %+v", data.Pairs[0])
	}
}

func TestServeReadyAndBusyPort(t *testing.T) {
	// Happy path: ready is emitted on the listening line, then ctx cancels.
	f := &fakeExec{lines: []string{"Server listening on TCP port 5001"}, hold: true}
	var ready atomic.Bool
	env := &plugin.Env{Exec: f, Options: map[string]any{"port": 5001}, Ready: func() { ready.Store(true) }}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- New().(plugin.PairServerPlugin).Serve(ctx, env) }()
	deadline := time.Now().Add(2 * time.Second)
	for !ready.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !ready.Load() {
		t.Fatal("Ready was not called on listening line")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not return on ctx cancel")
	}
	if got := strings.Join(f.startArgv, " "); got != "iperf -i1 -s -p 5001" {
		t.Errorf("server argv = %q", got)
	}

	// Busy port must fail instead of reporting ready.
	f2 := &fakeExec{lines: []string{"bind failed: Address already in use"}, exitCode: 1}
	env2 := &plugin.Env{Exec: f2, Options: map[string]any{"port": 5001}, Ready: func() { t.Error("Ready must not be called on busy port") }}
	if err := New().(plugin.PairServerPlugin).Serve(context.Background(), env2); err == nil || !strings.Contains(err.Error(), "already in use") {
		t.Errorf("busy port error = %v", err)
	}
}
