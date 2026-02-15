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

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/infra/db"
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
	var syntaxError *json.SyntaxError
	if errors.As(err, &syntaxError) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON in request body"})
		return
	}
	var unmarshalTypeError *json.UnmarshalTypeError
	if errors.As(err, &unmarshalTypeError) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON in request body"})
		return
	}
	var ginError gin.Error
	if errors.As(err, &ginError) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request", "details": ginError.JSON()})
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
	if errors.Is(err, db.ErrNotFound) {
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
