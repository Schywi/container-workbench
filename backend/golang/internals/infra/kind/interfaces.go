package kind

import (
	"time"

	"sigs.k8s.io/kind/pkg/cluster"
)

// ConfigProvider defines the interface for configuration management
type ConfigProvider interface {
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
	GetDuration(key string) time.Duration
}

// CommandRunner defines the interface for executing commands
type CommandRunner interface {
	RunWithEnv(env []string, name string, args ...string) error
}

// KindProvider defines the interface for Kind cluster operations
type KindProvider interface {
	Create(name string, options ...cluster.CreateOption) error
	Delete(name, kubeConfigPath string) error
	ExportKubeConfig(name, kubeConfigPath string, internal bool) error
	List() ([]string, error)
}
