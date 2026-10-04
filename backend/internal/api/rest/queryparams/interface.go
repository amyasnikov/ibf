package queryparams

import "github.com/amyasnikov/infrabuf/internal/ports/repository"

type qSet interface {
	baseQueryOptions() []repository.QueryOption
	setParsed()
	getRawValues() map[string][]string
}
