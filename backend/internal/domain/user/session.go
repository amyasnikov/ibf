package user

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

const (
	DefaultSessionTTL = 30 * 24 * time.Hour // 30 days
	sessionIDBytes    = 32                  // 32 bytes = 64 hex chars
)

type Session struct {
	ID        string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

func NewSession(userID int64, ttl time.Duration) (Session, error) {
	id, err := GenerateSessionID()
	if err != nil {
		return Session{}, err
	}
	now := time.Now().UTC()
	return Session{
		ID:        id,
		UserID:    userID,
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}, nil
}

func (s *Session) IsExpired() bool {
	return time.Now().UTC().After(s.ExpiresAt)
}

func GenerateSessionID() (string, error) {
	b := make([]byte, sessionIDBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
