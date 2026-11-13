package mcp

import (
	"github.com/amyasnikov/infrabuf/internal/api/rest"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

// requestError reports an invalid MCP tool call in the REST error shape.
type requestError struct {
	kind   meta.ErrorKind
	detail string
}

func (e requestError) Error() string             { return e.detail }
func (e requestError) Summary() string           { return e.detail }
func (e requestError) ErrorKind() meta.ErrorKind { return e.kind }
func (e requestError) ErrorExtra() any           { return nil }

func unknownOperationError() requestError {
	return requestError{kind: rest.ErrorKindNotFound, detail: "unknown operation"}
}
