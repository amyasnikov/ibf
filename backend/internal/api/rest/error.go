package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

const (
	ErrorKindMalformed   meta.ErrorKind = "malformed"
	ErrorKindNotFound    meta.ErrorKind = "notfound"
	ErrorKindRateLimited meta.ErrorKind = "rate_limited"
	ErrorKindUnspecified meta.ErrorKind = "unspecified"
	ErrorKindUnexpected  meta.ErrorKind = "unexpected"
	ErrorKindTimeout     meta.ErrorKind = "timeout"
)

type ApiError struct {
	Code     uint           `json:"code"`
	Category meta.ErrorKind `json:"category"`
	Detail   string         `json:"detail"`
	Extra    any            `json:"extra,omitempty"`
}

var errorCodes = map[meta.ErrorKind]uint{
	meta.ErrorKindValidation:      http.StatusUnprocessableEntity,
	meta.ErrorKindAuthentication:  http.StatusUnauthorized,
	meta.ErrorKindAuthorization:   http.StatusForbidden,
	meta.ErrorKindDeletionBlocked: http.StatusConflict,
	ErrorKindMalformed:            http.StatusBadRequest,
	ErrorKindUnspecified:          http.StatusBadRequest,
	ErrorKindNotFound:             http.StatusNotFound,
	ErrorKindRateLimited:          http.StatusTooManyRequests,
	ErrorKindTimeout:              http.StatusGatewayTimeout,
	ErrorKindUnexpected:           http.StatusInternalServerError,
}

// NewApiError maps an error to the unified API error response shape.
func NewApiError(err error) ApiError {
	if errors.Is(err, io.EOF) {
		return newError(ErrorKindMalformed, "request body is required", nil)
	}
	if _, ok := errors.AsType[*json.SyntaxError](err); ok {
		return newError(ErrorKindMalformed, "invalid JSON in request body", nil)
	}
	if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		return newError(ErrorKindMalformed, "invalid JSON in request body", nil)
	}
	if ginError, ok := errors.AsType[gin.Error](err); ok {
		detail := "bad request"
		if ginError.Err != nil {
			detail = ginError.Err.Error()
		}
		return newError(ErrorKindMalformed, detail, nil)
	}
	if _, ok := errors.AsType[validator.ValidationErrors](err); ok {
		return newError(ErrorKindMalformed, err.Error(), nil)
	}
	if errors.Is(err, context.Canceled) {
		return newError(ErrorKindTimeout, "request canceled", nil)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return newError(ErrorKindTimeout, "request timed out", nil)
	}
	if errors.Is(err, repository.ErrNotFound) {
		return newError(ErrorKindNotFound, "not found", nil)
	}
	if e, ok := err.(ExpectedError); ok {
		return newError(e.ErrorKind(), err.Error(), expectedErrorExtra(err, e.ErrorKind()))
	}
	return newError(ErrorKindUnexpected, err.Error(), nil)
}

func newError(category meta.ErrorKind, detail string, extra any) ApiError {
	code, ok := errorCodes[category]
	if !ok {
		category = ErrorKindUnexpected
		code = errorCodes[category]
	}
	return ApiError{
		Code:     code,
		Category: category,
		Detail:   detail,
		Extra:    extra,
	}
}

func expectedErrorExtra(err error, kind meta.ErrorKind) any {
	if kind != meta.ErrorKindValidation {
		return nil
	}
	return validationExtra(err)
}

func validationExtra(err error) meta.EntityValidationError {
	if e, ok := errors.AsType[meta.EntityValidationError](err); ok {
		return e
	}
	if e, ok := errors.AsType[meta.DuplicateFieldError](err); ok {
		validationErr := meta.NewEntityValidationError(e.Entity)
		for fieldName, duplicateValue := range e.Fields {
			validationErr.AddError(meta.NewFieldError(
				fieldName,
				fmt.Sprintf("duplicate value %q", duplicateValue),
			))
		}
		return validationErr
	}
	if e, ok := errors.AsType[meta.FieldError](err); ok {
		return e.AsValidationError("")
	}
	return meta.NewEntityValErrorGeneral("", err.Error())
}
