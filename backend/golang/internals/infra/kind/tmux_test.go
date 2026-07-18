package kind

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type recordingTmuxRunner struct {
	mu    sync.Mutex
	calls []string
	errs  map[string]error
}

func (r *recordingTmuxRunner) Run(name string, args ...string) error {
	call := strings.Join(append([]string{name}, args...), " ")

	r.mu.Lock()
	r.calls = append(r.calls, call)
	err := r.errs[call]
	r.mu.Unlock()

	return err
}

func (r *recordingTmuxRunner) Calls() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]string, len(r.calls))
	copy(out, r.calls)
	return out
}

func TestCreateTmuxSessionWithRunner(t *testing.T) {
	runner := &recordingTmuxRunner{
		errs: map[string]error{
			"tmux has-session -t kind-clusters": errors.New("missing"),
		},
	}

	err := createTmuxSessionWithRunner(runner, []ClusterInfo{
		{Name: "alpha", KubeConfigPath: "/tmp/alpha.yaml"},
		{Name: "beta", KubeConfigPath: "/tmp/beta.yaml"},
	})
	require.NoError(t, err)

	require.Equal(t, []string{
		"tmux has-session -t kind-clusters",
		"tmux new-session -d -s kind-clusters -n alpha",
		"tmux send-keys -t kind-clusters:0 export KUBECONFIG=/tmp/alpha.yaml C-m",
		"tmux send-keys -t kind-clusters:0 kubectl get nodes C-m",
		"tmux new-window -t kind-clusters -n beta",
		"tmux send-keys -t kind-clusters:1 export KUBECONFIG=/tmp/beta.yaml C-m",
		"tmux send-keys -t kind-clusters:1 kubectl get nodes C-m",
		"tmux attach-session -t kind-clusters",
	}, runner.Calls())
}

func TestCreateTmuxSessionWithRunnerRejectsEmptyInput(t *testing.T) {
	runner := &recordingTmuxRunner{}

	err := createTmuxSessionWithRunner(runner, nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one cluster")
}

func TestStopTmuxSessionWithRunner(t *testing.T) {
	runner := &recordingTmuxRunner{
		errs: map[string]error{},
	}

	err := stopTmuxSessionWithRunner(runner)
	require.NoError(t, err)
	require.Equal(t, []string{
		"tmux has-session -t kind-clusters",
		"tmux kill-session -t kind-clusters",
	}, runner.Calls())
}
