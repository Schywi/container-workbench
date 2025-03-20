package kind

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// ViperConfigProvider implements ConfigProvider interface using Viper
type ViperConfigProvider struct {
	viper *viper.Viper
}

// GetString gets a string configuration value
func (v *ViperConfigProvider) GetString(key string) string {
	return v.viper.GetString(key)
}

// GetInt gets an integer configuration value
func (v *ViperConfigProvider) GetInt(key string) int {
	return v.viper.GetInt(key)
}

// GetBool gets a boolean configuration value
func (v *ViperConfigProvider) GetBool(key string) bool {
	return v.viper.GetBool(key)
}

// GetDuration gets a duration configuration value
func (v *ViperConfigProvider) GetDuration(key string) time.Duration {
	return v.viper.GetDuration(key)
}

// initDefaultConfig initializes a default configuration provider
func initDefaultConfig() ConfigProvider {
	v := viper.New()
	
	// Set defaults
	v.SetDefault("kind.log_level", "info")
	v.SetDefault("kind.default_timeout", "5m")
	v.SetDefault("kind.wait_interval", "5s")
	v.SetDefault("kind.max_retries", 10)
	
	// Read from environment variables
	v.AutomaticEnv()
	v.SetEnvPrefix("KIND")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	
	// Load configuration file if it exists
	configFile := os.Getenv("KIND_CONFIG_FILE")
	if configFile != "" {
		v.SetConfigFile(configFile)
		if err := v.ReadInConfig(); err != nil {
			// Just log the error, don't fail
			log.Printf("Error reading config file: %v", err)
		}
	}
	
	return &ViperConfigProvider{viper: v}
}