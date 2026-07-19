package block

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/filevalidation"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/api"
)

type Validator interface {
	datasource.CodeValidator
	ValidateValues(ctx context.Context, blk *filevalidation.BlockRepr) error
	GetType() filevalidation.ValidatorType
	GetDataSource() meta.Link
	GetPath() string
	GetContext() filevalidation.ValidationContext
	Warning() error
	SetAPIClient(client api.APIClient)
}
