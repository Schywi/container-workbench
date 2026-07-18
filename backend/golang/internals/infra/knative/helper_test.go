package knative

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGenerateKnativeServiceNameIntegration(t *testing.T) {
	knc := &KnativeClient{}

	t.Run("Scenario: GenerateKnativeServiceName with valid prefix", func(t *testing.T) {
		t.Run("Given: a valid prefix 'containers'", func(t *testing.T) {
			var prefix PrefixName = "containers"
			t.Run("When: GenerateKnativeServiceName is called", func(t *testing.T) {
				name, err := knc.GenerateKnativeServiceName(prefix)
				t.Run("Then: A valid service name is generated", func(t *testing.T) {
					assert.NoError(t, err)
					t.Log(name)
					// The expected format is: containers- followed by exactly 10 lowercase hex characters.
					assert.Regexp(t, `^containers-[a-f0-9]{10}$`, name)
				})
			})
		})
	})

	t.Run("Scenario: GenerateKnativeServiceName with uppercase prefix", func(t *testing.T) {
		t.Run("Given: an uppercase prefix 'Containers'", func(t *testing.T) {
			var prefix PrefixName = "Containers"

			t.Run("When: GenerateKnativeServiceName is called", func(t *testing.T) {
				_, err := knc.GenerateKnativeServiceName(prefix)
				t.Log(err)
				t.Run("Then: An error is returned because the prefix must be lowercase", func(t *testing.T) {
					assert.Error(t, err)
				})
			})
		})
	})

	t.Run("Scenario: GenerateKnativeServiceName with invalid characters in prefix", func(t *testing.T) {
		t.Run("Given: a prefix with invalid characters 'containers_123'", func(t *testing.T) {
			var prefix PrefixName = "containers_123"

			t.Run("When: GenerateKnativeServiceName is called", func(t *testing.T) {
				_, err := knc.GenerateKnativeServiceName(prefix)
				t.Log(err)
				t.Run("Then: An error is returned due to invalid characters", func(t *testing.T) {
					assert.Error(t, err)
				})
			})
		})
	})

	t.Run("Scenario: GenerateKnativeServiceName with too long prefix", func(t *testing.T) {
		t.Run("Given: a prefix longer than 62 characters", func(t *testing.T) {
			// Create a prefix of 63 characters.
			var prefix PrefixName = ""
			for i := 0; i < 63; i++ {
				prefix += "a"
			}
			t.Run("When: GenerateKnativeServiceName is called", func(t *testing.T) {
				_, err := knc.GenerateKnativeServiceName(prefix)
				t.Log(err)
				t.Run("Then: An error is returned because the prefix is too long", func(t *testing.T) {
					assert.Error(t, err)
				})
			})
		})
	})

	t.Run("Scenario: Generated name exceeds 63 characters", func(t *testing.T) {
		t.Run("Given: a prefix that when combined with the random suffix exceeds 63 characters", func(t *testing.T) {
			// Create a prefix of 60 characters.
			var prefix PrefixName = ""
			for i := 0; i < 60; i++ {
				prefix += "a"
			}
			t.Run("When: GenerateKnativeServiceName is called", func(t *testing.T) {
				_, err := knc.GenerateKnativeServiceName(prefix)
				t.Log(err)
				t.Run("Then: An error is returned because the generated name exceeds 63 characters", func(t *testing.T) {
					assert.Error(t, err)
				})
			})
		})
	})
}
