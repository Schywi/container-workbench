package knative

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
)


// GenerateKnativeServiceName creates a Kubernetes DNS-1035 compliant service name.
func (k *KnativeClient) GenerateKnativeServiceName(prefix PrefixName) (string, error) {
	isValid := string(prefix)
	if !k.IsValidPrefix(isValid) {
		return "", errors.New("invalid prefix: must start with a lowercase letter, contain only [a-z0-9-], and be shorter than 63 characters")
	}

	randomSuffix, err := generateRandomSuffix(10) // 10 hex chars
	if err != nil {
		return "", fmt.Errorf("failed to generate random suffix: %v", err)
	}

	name := fmt.Sprintf("%s-%s", prefix, randomSuffix)
	if len(name) > 63 {
		return "", errors.New("generated name exceeds 63 characters")
	}

	return name, nil
}

// isValidPrefix checks if a prefix follows DNS-1035 naming rules.
func (k *KnativeClient) IsValidPrefix(prefix string) bool {
	const dns1035Regex = "^[a-z]([-a-z0-9]*[a-z0-9])?$"
	match, _ := regexp.MatchString(dns1035Regex, prefix)
	return match && len(prefix) <= 62
}

// generateRandomSuffix generates a random hexadecimal string of the given length.
func generateRandomSuffix(byteLength int) (string, error) {
	b := make([]byte, byteLength/2) // Hex string is twice the byte length
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
