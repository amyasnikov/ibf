package rest

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/gin-gonic/gin"
)

func RergisterAll(r gin.IRouter, prefix string, controllers ...Controller) {
	for _, controller := range controllers {
		controller.Register(r.Group(prefix))
	}
}

func handleError(c *gin.Context, err error) {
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
	if e, ok := err.(meta.EntityValidationError); ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation failed", "details": e})
		return
	}
	if e, ok := err.(meta.DuplicateFieldError); ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "duplicate field", "details": e})
		return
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

func extractDataSourceID(c *gin.Context) int64 {
	return extractPathID(c, "datasource_id")
}
