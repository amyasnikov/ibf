package user

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	TokenPrefix       = "ibf_"
	tokenIDBytes      = 8
	tokenPrivateBytes = 16 // 128 bits of entropy
	tokenHashBytes    = 16 // 128-bit hash
)

// ApiToken represents an API token entity. The raw token value is never stored;
// only its 128-bit hash is persisted in TokenHash.
type ApiToken struct {
	ID        int64
	UserID    int64
	Name      string
	TokenHash []byte
	ExpiresAt *time.Time
	CreatedAt time.Time
}

// GeneratedApiToken pairs an ApiToken with its full raw string (shown once at creation).
type GeneratedApiToken struct {
	Token ApiToken
	Raw   string
}

// GenerateApiToken creates a new API token with a random positive int64 ID and
// a 128-bit private part encoded as base64url (no padding).
func GenerateApiToken(userID int64, name string, expiresAt *time.Time) (GeneratedApiToken, error) {
	var idBytes [tokenIDBytes]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return GeneratedApiToken{}, err
	}
	id := int64(binary.BigEndian.Uint64(idBytes[:])) & math.MaxInt64

	var privateBytes [tokenPrivateBytes]byte
	if _, err := rand.Read(privateBytes[:]); err != nil {
		return GeneratedApiToken{}, err
	}
	private := base64.RawURLEncoding.EncodeToString(privateBytes[:])

	token := ApiToken{
		ID:        id,
		UserID:    userID,
		Name:      name,
		TokenHash: HashApiTokenPrivate(privateBytes[:]),
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}

	raw := fmt.Sprintf("%s%d.%s", TokenPrefix, id, private)
	return GeneratedApiToken{Token: token, Raw: raw}, nil
}

// ParseApiToken extracts the ID and private part from a raw token string.
func ParseApiToken(raw string) (id int64, private string, err error) {
	if !strings.HasPrefix(raw, TokenPrefix) {
		return 0, "", fmt.Errorf("invalid token prefix")
	}
	rest := raw[len(TokenPrefix):]
	parts := strings.SplitN(rest, ".", 2)
	if len(parts) != 2 {
		return 0, "", fmt.Errorf("invalid token format")
	}
	id, err = strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, "", fmt.Errorf("invalid token id")
	}
	return id, parts[1], nil
}

// HashApiTokenPrivate returns the 128-bit SHA-256 hash of the raw private bytes.
func HashApiTokenPrivate(privateBytes []byte) []byte {
	h := sha256.Sum256(privateBytes)
	return h[:tokenHashBytes]
}
