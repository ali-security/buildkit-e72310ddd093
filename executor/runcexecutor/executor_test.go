//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")
	require.NoError(t, os.Mkdir(root, 0o700))

	w := &runcExecutor{
		root:    root,
		running: make(map[string]chan error),
	}
	_, err := w.Run(context.TODO(), "../escape", executor.Mount{}, nil, executor.ProcessInfo{}, nil)
	require.ErrorContains(t, err, "invalid container id")

	_, err = os.Lstat(filepath.Join(root, "..", "escape"))
	require.True(t, os.IsNotExist(err), "bundle must not be created outside of the executor root")
}
