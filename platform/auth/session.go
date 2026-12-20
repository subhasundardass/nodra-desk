package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

const (
	sessionTokenBytes = 32
	defaultSessionTTL = 24 * time.Hour
	idleSessionTTL    = 30 * time.Minute
)

func GenerateSessionToken() (string, error) {
	randomBytes := make([]byte, sessionTokenBytes)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", errors.New("could not generate session token")
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

func HashSessionToken(token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", errors.New("session token is required")
	}

	hash := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(hash[:]), nil
}

func NewSessionExpiry(now time.Time) time.Time {
	return now.Add(idleSessionTTL)
}

func NewIdleSessionExpiry(now, createdAt time.Time) time.Time {
	idleExpiry := now.Add(idleSessionTTL)
	absoluteExpiry := createdAt.Add(defaultSessionTTL)
	if absoluteExpiry.Before(idleExpiry) {
		return absoluteExpiry
	}
	return idleExpiry
}

func SessionAbsoluteExpiry(createdAt time.Time) time.Time {
	return createdAt.Add(defaultSessionTTL)
}
