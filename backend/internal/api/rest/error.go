package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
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
	Code     int            `json:"code"`
	Category meta.ErrorKind `json:"category"`
	Detail   string         `json:"detail"`
	Extra    any            `json:"extra,omitempty"`
}

var errorCodes = map[meta.ErrorKind]int{
	meta.ErrorKindValidation:      http.StatusUnprocessableEntity,
	meta.ErrorKindAuthentication:  http.StatusUnauthorized,
	meta.ErrorKindAuthorization:   http.StatusForbidden,
	meta.ErrorKindDeletionBlocked: http.StatusConflict,
	meta.ErrorKindEntityLocked:    http.StatusConflict,
	meta.ErrorKindConflict:        http.StatusConflict,
	ErrorKindMalformed:            http.StatusBadRequest,
	ErrorKindUnspecified:          http.StatusBadRequest,
	ErrorKindNotFound:             http.StatusNotFound,
	ErrorKindRateLimited:          http.StatusTooManyRequests,
	ErrorKindTimeout:              http.StatusGatewayTimeout,
	ErrorKindUnexpected:           http.StatusInternalServerError,
}

func init() {
	if validate, ok := binding.Validator.Engine().(*validator.Validate); ok {
		validate.RegisterTagNameFunc(func(field reflect.StructField) string {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "" || name == "-" {
				name = strings.SplitN(field.Tag.Get("form"), ",", 2)[0]
			}
			if name != "" && name != "-" {
				return name
			}
			return field.Name
		})
	}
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
	if _, ok := errors.AsType[*strconv.NumError](err); ok {
		return newError(ErrorKindMalformed, "invalid query parameter", nil)
	}
	if _, ok := errors.AsType[*time.ParseError](err); ok {
		return newError(ErrorKindMalformed, "invalid timestamp", nil)
	}
	if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
		return bindingValidationApiError(validationErrors)
	}
	if ginError, ok := errors.AsType[gin.Error](err); ok {
		detail := "bad request"
		if ginError.Err != nil {
			detail = ginError.Err.Error()
		}
		return newError(ErrorKindMalformed, detail, nil)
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
	if duplicateErr, ok := errors.AsType[meta.DuplicateFieldError](err); ok {
		return duplicateValidationApiError(duplicateErr)
	}
	if e, ok := errors.AsType[expectedError](err); ok {
		return newError(e.ErrorKind(), e.Summary(), e.ErrorExtra())
	}
	slog.Error("unexpected error occured", "detail", err.Error())
	return newError(ErrorKindUnexpected, err.Error(), nil)
}

func bindingValidationApiError(fieldErrors validator.ValidationErrors) ApiError {
	validationErr := meta.NewEntityValidationError("Request")
	for _, fieldErr := range fieldErrors {
		field := fieldErr.Namespace()
		if _, nested, found := strings.Cut(field, "."); found {
			field = nested
		}
		validationErr.AddError(meta.NewFieldError(field, bindingValidationMessage(fieldErr)))
	}
	return newError(meta.ErrorKindValidation, validationErr.Summary(), validationErr)
}

func bindingValidationMessage(fieldErr validator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return "field is required"
	case "max":
		return fmt.Sprintf("must be at most %s", fieldErr.Param())
	case "min":
		return fmt.Sprintf("must be at least %s", fieldErr.Param())
	case "gt":
		return fmt.Sprintf("must be greater than %s", fieldErr.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fieldErr.Param())
	default:
		return "invalid value"
	}
}

func duplicateValidationApiError(duplicateErr meta.DuplicateFieldError) ApiError {
	validationErr := meta.NewEntityValidationError(duplicateErr.Entity)
	for field := range duplicateErr.Fields {
		validationErr.AddError(meta.NewFieldError(jsonFieldName(field), "already exists"))
	}
	return newError(meta.ErrorKindValidation, duplicateErr.Summary(), validationErr)
}

func jsonFieldName(name string) string {
	var result strings.Builder
	for index, char := range name {
		if unicode.IsUpper(char) {
			if index > 0 {
				result.WriteByte('_')
			}
			char = unicode.ToLower(char)
		}
		result.WriteRune(char)
	}
	return result.String()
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
