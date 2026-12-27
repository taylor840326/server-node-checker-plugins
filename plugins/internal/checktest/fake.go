// Package checktest provides a small fake Executor for plugin unit tests.
package checktest

import (
	"context"
	"io/fs"

	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

type FakeExec struct {
	RunFn func(argv []string, opts node.RunOptions) (node.Result, error)
	Calls [][]string
	Opts  []node.RunOptions
}

func (f *FakeExec) Name() string { return "fake" }

func (f *FakeExec) Run(ctx context.Context, argv []string, opts node.RunOptions) (node.Result, error) {
	f.Calls = append(f.Calls, append([]string(nil), argv...))
	f.Opts = append(f.Opts, opts)
	if f.RunFn != nil {
		return f.RunFn(argv, opts)
	}
	return node.Result{}, nil
}

func (f *FakeExec) Start(ctx context.Context, argv []string, opts node.RunOptions, onLine func(string)) (node.Handle, error) {
	return &fakeHandle{}, nil
}

func (f *FakeExec) Copy(ctx context.Context, localPath, remotePath string, mode fs.FileMode) error {
	return nil
}

func (f *FakeExec) Close() error { return nil }

type fakeHandle struct{}

func (h *fakeHandle) Wait() node.Result { return node.Result{} }
func (h *fakeHandle) Stop() error       { return nil }

func Env(exec *FakeExec, opts map[string]any) *plugin.Env {
	return &plugin.Env{Node: node.Node{Name: "n1"}, Exec: exec, Options: opts}
}
