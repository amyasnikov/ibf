package queryparams

import "github.com/amyasnikov/ibf/internal/ports/repository"

type qSet interface {
	baseQueryOptions() []repository.QueryOption
	setParsed()
	getRawValues() map[string][]string
}
