package rest

import (
	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

// ProtectedRoutes groups authenticated routes by the API token grant their mutating requests need.
// Controllers mark a route by registering it on the matching router.
type ProtectedRoutes struct {
	Default   gin.IRouter // mutating requests need the write grant
	Workflows gin.IRouter // starting workflows other than apply
	Apply     gin.IRouter // applying planned changes
}

func NewProtectedRoutes(r gin.IRouter) ProtectedRoutes {
	return ProtectedRoutes{
		Default:   r.Group("", RequireTokenGrant(user.GrantWrite)),
		Workflows: r.Group("", RequireTokenGrant(user.GrantWorkflows)),
		Apply:     r.Group("", RequireTokenGrant(user.GrantApply)),
	}
}
