package rest

import (
	"errors"
	"io"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
)

type MessageResponse struct {
	Message string `json:"message"`
}

func RergisterAll(r gin.IRouter, prefix string, controllers ...controller) {
	for _, controller := range controllers {
		controller.Register(r.Group(prefix))
	}
}

func handleError(c *gin.Context, err error) {
	apiErr := NewApiError(err)
	c.JSON(apiErr.Code, apiErr)
}

func extractPathID(c *gin.Context, param string) int64 {
	idParam := c.Param(param)
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		apiErr := newError(ErrorKindMalformed, "invalid id", nil)
		c.JSON(apiErr.Code, apiErr)
		return 0
	}
	return id
}

func extractID(c *gin.Context) int64 {
	return extractPathID(c, "id")
}

func bindOptionalJSON(c *gin.Context, obj any) error {
	if err := c.ShouldBindJSON(obj); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func setSessionCookie(c *gin.Context, sessionID string, maxAge time.Duration) {
	c.SetCookie(
		sessionCookieName,
		sessionID,
		int(maxAge.Seconds()),
		"/",
		"",
		false, // secure
		true,  // httpOnly
	)
}

func clearSessionCookie(c *gin.Context) {
	c.SetCookie(sessionCookieName, "", -1, "/", "", false, true)
}

func handler(fn func(c *gin.Context, caller user.User) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		caller, ok := user.UserFromContext(c.Request.Context())
		if !ok {
			apiErr := newError(meta.ErrorKindAuthentication, "authentication required", nil)
			c.JSON(apiErr.Code, apiErr)
			return
		}
		err := fn(c, caller)
		if err != nil {
			handleError(c, err)
			return
		}
	}
}

func handlerWithId(fn func(c *gin.Context, caller user.User, id int64) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		caller, ok := user.UserFromContext(c.Request.Context())
		if !ok {
			apiErr := newError(meta.ErrorKindAuthentication, "authentication required", nil)
			c.JSON(apiErr.Code, apiErr)
			return
		}
		id := extractID(c)
		if id <= 0 {
			return
		}
		err := fn(c, caller, id)
		if err != nil {
			handleError(c, err)
			return
		}
	}
}

func extractQSet[Q qSet](c *gin.Context, caller user.User) Q {
	var qset Q
	qset.SetCaller(caller)
	qset.UpdateRaw(c.Request.URL.Query())
	return qset
}
