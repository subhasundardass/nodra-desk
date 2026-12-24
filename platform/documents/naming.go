package documents

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// NameFromField converts a scalar DocType field value into a document name.
func NameFromField(value any) (string, error) {
	if value == nil {
		return "", errors.New("the configured naming field is required")
	}
	switch value.(type) {
	case map[string]any, []any:
		return "", errors.New("the configured naming field must contain a scalar value")
	}
	name := strings.TrimSpace(fmt.Sprint(value))
	if name == "" {
		return "", errors.New("the configured naming field is required")
	}
	if len(name) > 140 {
		return "", errors.New("the configured naming field cannot exceed 140 characters")
	}
	for _, character := range name {
		if unicode.IsControl(character) {
			return "", errors.New("the configured naming field cannot contain control characters")
		}
	}
	return name, nil
}

// GenerateHashName returns a cryptographically random 20-character hexadecimal name.
func GenerateHashName() (string, error) {
	value := make([]byte, 10)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("generate document name: %w", err)
	}
	return hex.EncodeToString(value), nil
}
