package authz

import (
	"fmt"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

func RequireTokenGrant(caller user.User, grant user.Grant) error {
	if !caller.Allows(grant) {
		return meta.NewAuthorizationError(fmt.Sprintf("API token does not allow %s operations", grant))
	}
	return nil
}
