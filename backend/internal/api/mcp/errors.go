package mcp

import (
	"github.com/amyasnikov/infrabuf/internal/api/rest"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type requestError string

func (e requestError) Error() string             { return string(e) }
func (e requestError) Summary() string           { return string(e) }
func (e requestError) ErrorKind() meta.ErrorKind { return rest.ErrorKindUnspecified }
func (e requestError) ErrorExtra() any           { return nil }

type malformedError string

func (e malformedError) Error() string             { return string(e) }
func (e malformedError) Summary() string           { return string(e) }
func (e malformedError) ErrorKind() meta.ErrorKind { return rest.ErrorKindMalformed }
func (e malformedError) ErrorExtra() any           { return nil }
