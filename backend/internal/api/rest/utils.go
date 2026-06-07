package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func RergisterAll(r gin.IRouter, prefix string, controllers ...Controller) {
	for _, controller := range controllers {
		controller.Register(r.Group(prefix))
	}
}

func handleError(c *gin.Context, err error) {
	if errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body is required"})
		return
	}
	if _, ok := errors.AsType[*json.SyntaxError](err); ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON in request body"})
		return
	}
	if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON in request body"})
		return
	}
	if ginError, ok := errors.AsType[gin.Error](err); ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request", "details": ginError.JSON()})
		return
	}
	if _, ok := errors.AsType[validator.ValidationErrors](err); ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request", "details": err.Error()})
		return
	}
	if errors.Is(err, context.Canceled) {
		c.JSON(http.StatusRequestTimeout, gin.H{"error": "request canceled"})
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		c.JSON(http.StatusRequestTimeout, gin.H{"error": "request timed out"})
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if e, ok := err.(ExpectedError); ok {
		switch e.ErrorKind() {
		case meta.ErrorKindValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "validation failed", "details": e})
			return
		case meta.ErrorKindAuthentication:
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication failed", "details": e})
			return
		case meta.ErrorKindAuthorization:
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied", "details": e})
			return
		case meta.ErrorKindConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "conflict", "details": e})
			return
		}
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}

func extractPathID(c *gin.Context, param string) int64 {
	idParam := c.Param(param)
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0
	}
	return id
}

func extractID(c *gin.Context) int64 {
	return extractPathID(c, "id")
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
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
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
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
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
