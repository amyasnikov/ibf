package user

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

const (
	TokenPrefix       = "ibf_"
	tokenIDBytes      = 8
	tokenPrivateBytes = 16 // 128 bits of entropy
	tokenHashBytes    = 16 // 128-bit hash
)

// Grant is a capability an API token needs beyond reading.
type Grant string

const (
	GrantWrite     Grant = "write"
	GrantWorkflows Grant = "workflows"
	GrantApply     Grant = "apply"
)

// TokenGrants lists the grants of an API token. Reading is always allowed.
type TokenGrants struct {
	Write     bool
	Workflows bool
	Apply     bool
}

func (g TokenGrants) Allows(grant Grant) bool {
	switch grant {
	case GrantWrite:
		return g.Write
	case GrantWorkflows:
		return g.Workflows
	case GrantApply:
		return g.Apply
	}
	return false
}

func (g TokenGrants) IsFull() bool {
	return g.Write && g.Workflows && g.Apply
}

type ApiToken struct {
	ID        int64
	Name      string
	User      meta.Link
	Grants    TokenGrants
	TokenHash []byte
	ExpiresAt *time.Time
	CreatedAt time.Time
}

func (t *ApiToken) Validate() error {
	errs := meta.NewEntityValidationError("ApiToken")
	errs.AddError(meta.ValidateFieldLength("name", t.Name, 1, 255))
	return errs.Err()
}

func (t ApiToken) SecretMatches(token GeneratedToken) bool {
	return subtle.ConstantTimeCompare(token.Hash(), t.TokenHash) == 1
}

func (t ApiToken) IsExpired() bool {
	return t.ExpiresAt != nil && time.Now().UTC().After(*t.ExpiresAt)
}

func (t *ApiToken) SetNew(generated GeneratedToken) {
	t.ID = generated.ID
	t.TokenHash = generated.Hash()
	t.CreatedAt = time.Now().UTC()
}

type GeneratedToken struct {
	ID     int64
	Secret string
}

func (t GeneratedToken) RawToken() string {
	secretUrlEncoded := base64.RawURLEncoding.EncodeToString([]byte(t.Secret))
	return fmt.Sprintf("%s%d.%s", TokenPrefix, t.ID, secretUrlEncoded)
}

func (t GeneratedToken) Hash() []byte {
	hash := sha256.Sum256([]byte(t.Secret))
	return hash[:tokenHashBytes]
}

func ParseToken(rawToken string) (GeneratedToken, error) {
	if !strings.HasPrefix(rawToken, TokenPrefix) {
		return GeneratedToken{}, fmt.Errorf("invalid token prefix")
	}
	rest := rawToken[len(TokenPrefix):]
	parts := strings.SplitN(rest, ".", 2)
	if len(parts) != 2 {
		return GeneratedToken{}, fmt.Errorf("invalid token format")
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id <= 0 {
		return GeneratedToken{}, fmt.Errorf("invalid token id")
	}
	secret, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return GeneratedToken{}, fmt.Errorf("cannot decode token base64url: %w", err)
	}
	if len(secret) != tokenPrivateBytes {
		return GeneratedToken{}, fmt.Errorf("invalid token secret length")
	}
	return GeneratedToken{
		ID:     id,
		Secret: string(secret),
	}, nil
}

func genToken() (GeneratedToken, error) {
	var idBytes [tokenIDBytes]byte
	var id int64
	for id == 0 {
		if _, err := rand.Read(idBytes[:]); err != nil {
			return GeneratedToken{}, err
		}
		id = int64(binary.BigEndian.Uint64(idBytes[:])) & math.MaxInt64
	}
	var privateBytes [tokenPrivateBytes]byte
	if _, err := rand.Read(privateBytes[:]); err != nil {
		return GeneratedToken{}, err
	}
	return GeneratedToken{
		ID:     id,
		Secret: string(privateBytes[:]),
	}, nil
}

func GenerateToken() GeneratedToken {
	token, err := genToken()
	if err != nil {
		panic(fmt.Sprintf("cannot generate new token: %s", err.Error()))
	}
	return token
}
