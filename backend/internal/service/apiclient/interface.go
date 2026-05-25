package apiclient

import "github.com/amyasnikov/iacinator/internal/domain/meta"

type expectedError interface {
	ErrorKind() meta.ErrorKind
}
