package kind

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/kind/pkg/apis/config/v1alpha4"
	"sigs.k8s.io/kind/pkg/cluster"
)

type fakeKindProvider struct {
	createFn func(name string, options ...cluster.CreateOption) error
	deleteFn func(name, kubeConfigPath string) error
	exportFn func(name, kubeConfigPath string, internal bool) error
	listFn   func() ([]string, error)
}

func (f *fakeKindProvider) Create(name string, options ...cluster.CreateOption) error {
	if f.createFn != nil {
		return f.createFn(name, options...)
	}
	return nil
}

func (f *fakeKindProvider) Delete(name, kubeConfigPath string) error {
	if f.deleteFn != nil {
		return f.deleteFn(name, kubeConfigPath)
	}
	return nil
}

func (f *fakeKindProvider) ExportKubeConfig(name, kubeConfigPath string, internal bool) error {
	if f.exportFn != nil {
		return f.exportFn(name, kubeConfigPath, internal)
	}
	return nil
}

func (f *fakeKindProvider) List() ([]string, error) {
	if f.listFn != nil {
		return f.listFn()
	}
	return nil, nil
}

func TestPrepareClusterConfigInitializesNetworking(t *testing.T) {
	cm := &ClusterManager{}

	cfg, err := cm.prepareClusterConfig(ClusterConfig{APIServerPort: 12345})
	require.NoError(t, err)
	require.NotNil(t, cfg.Networking)
	require.Equal(t, int32(12345), cfg.Networking.APIServerPort)
}

func TestGetClusterAPIServerURLReadsKubeconfig(t *testing.T) {
	cm := &ClusterManager{}
	dir := t.TempDir()
	path := dir + "/kind-test.yaml"
	require.NoError(t, os.WriteFile(path, []byte(`
apiVersion: v1
kind: Config
clusters:
- name: kind-test
  cluster:
    server: https://127.0.0.1:51234
contexts:
- name: kind-test
  context:
    cluster: kind-test
    user: kind-test
current-context: kind-test
users:
- name: kind-test
  user: {}
`), 0o600))

	url, err := cm.getClusterAPIServerURL(path)
	require.NoError(t, err)
	require.Equal(t, "https://127.0.0.1:51234", url)
}

func TestCreateKindClusterHonorsTimeout(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{})

	provider := &fakeKindProvider{
		createFn: func(name string, options ...cluster.CreateOption) error {
			close(started)
			<-release
			return nil
		},
	}

	cm := &ClusterManager{
		provider: provider,
		logger:   nil,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- cm.createKindCluster(context.Background(), "kind-test", &v1alpha4.Cluster{}, 20*time.Millisecond)
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("provider.Create was not invoked")
	}

	err := <-errCh
	require.Error(t, err)
	require.ErrorContains(t, err, "context deadline exceeded")

	close(release)
}
