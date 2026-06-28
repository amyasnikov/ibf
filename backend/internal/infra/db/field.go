package db

import (
	"fmt"
	"strings"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type domainModel interface {
	GetID() int64
}

type field interface {
	~string
}

type fieldResolver[D domainModel, F field] struct {
	extractMapping map[F]func(D) any
}

func (r *fieldResolver[D, F]) getValue(obj D, field F) any {
	fn, ok := r.extractMapping[field]
	if !ok {
		panic(fmt.Sprintf("cannot extract field %s from %T, no mapping configured", field, obj))
	}
	return fn(obj)
}

// arg numbers start from $2
func (r *fieldResolver[D, F]) getSQL(obj D, fields []F) (string, []any) {
	setClauses := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields))
	for i, field := range fields {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", string(field), i+2))
		args = append(args, r.getValue(obj, field))
	}
	return strings.Join(setClauses, ", "), args
}

func fieldsContain[F comparable](fields []F, field F) bool {
	for _, f := range fields {
		if f == field {
			return true
		}
	}
	return false
}

// resolvers for each domain model

var userFieldResolver fieldResolver[user.User, repository.UserField] = fieldResolver[user.User, repository.UserField]{
	extractMapping: map[repository.UserField]func(user.User) any{
		repository.UserFieldEmail:       func(u user.User) any { return u.Email },
		repository.UserFieldPassword:    func(u user.User) any { return u.PasswordHash },
		repository.UserFieldIsSuperuser: func(u user.User) any { return u.IsSuperuser },
	},
}

var teamFieldResolver fieldResolver[team.Team, repository.TeamField] = fieldResolver[team.Team, repository.TeamField]{
	extractMapping: map[repository.TeamField]func(team.Team) any{
		repository.TeamFieldShortName: func(t team.Team) any { return t.ShortName },
		repository.TeamFieldFullName:  func(t team.Team) any { return t.FullName },
	},
}

var dataFileFieldResolver fieldResolver[datasource.DataFile, repository.DataFileField] = fieldResolver[datasource.DataFile, repository.DataFileField]{
	extractMapping: map[repository.DataFileField]func(datasource.DataFile) any{
		repository.DataFileFieldPath:     func(df datasource.DataFile) any { return df.Path },
		repository.DataFileFieldData:     func(df datasource.DataFile) any { return df.Data },
		repository.DataFileFieldChecksum: func(df datasource.DataFile) any { return df.Checksum },
	},
}

var dataSourceFieldResolver fieldResolver[datasource.GenericDataSource, repository.DataSourceField] = fieldResolver[datasource.GenericDataSource, repository.DataSourceField]{
	extractMapping: map[repository.DataSourceField]func(datasource.GenericDataSource) any{
		repository.DataSourceFieldName:       func(gds datasource.GenericDataSource) any { return gds.Name },
		repository.DataSourceFieldTypeValues: func(gds datasource.GenericDataSource) any { return normalizeTypeValues(gds.TypeValues) },
	},
}

var providerTypeFieldResolver fieldResolver[domainprovider.ProviderType, repository.ProviderTypeField] = fieldResolver[domainprovider.ProviderType, repository.ProviderTypeField]{
	extractMapping: map[repository.ProviderTypeField]func(domainprovider.ProviderType) any{
		repository.ProviderTypeFieldVersion:         func(pt domainprovider.ProviderType) any { return pt.Version },
		repository.ProviderTypeFieldSchema:          func(pt domainprovider.ProviderType) any { return schemaBytes(pt.Schema) },
		repository.ProviderTypeFieldSchemaIsSyncing: func(pt domainprovider.ProviderType) any { return pt.SchemaIsSyncing },
	},
}

var providerFieldResolver fieldResolver[domainprovider.Provider, repository.ProviderField] = fieldResolver[domainprovider.Provider, repository.ProviderField]{
	extractMapping: map[repository.ProviderField]func(domainprovider.Provider) any{
		repository.ProviderFieldName:   func(p domainprovider.Provider) any { return p.Name },
		repository.ProviderFieldValues: func(p domainprovider.Provider) any { return valuesBytes(p.Values) },
	},
}

type infraUpdate struct {
	domaininfra.Infra
	TeamID int64
}

var infraFieldResolver fieldResolver[infraUpdate, repository.InfraField] = fieldResolver[infraUpdate, repository.InfraField]{
	extractMapping: map[repository.InfraField]func(infraUpdate) any{
		repository.InfraFieldTeamID:        func(i infraUpdate) any { return i.TeamID },
		repository.InfraFieldName:          func(i infraUpdate) any { return i.Name },
		repository.InfraFieldDescription:   func(i infraUpdate) any { return i.Description },
		repository.InfraFieldExecutable:    func(i infraUpdate) any { return i.Executable },
		repository.InfraFieldType:          func(i infraUpdate) any { return i.Type },
		repository.InfraFieldDedupIsSuffix: func(i infraUpdate) any { return i.DedupIsSuffix },
		repository.InfraFieldDedupLength:   func(i infraUpdate) any { return i.DedupLength },
	},
}

type infraTenantUpdate struct {
	domaininfra.InfraTenant
	GrantedToID *int64
}

var infraTenantFieldResolver fieldResolver[infraTenantUpdate, repository.InfraTenantField] = fieldResolver[infraTenantUpdate, repository.InfraTenantField]{
	extractMapping: map[repository.InfraTenantField]func(infraTenantUpdate) any{
		repository.InfraTenantFieldName:         func(t infraTenantUpdate) any { return t.Name },
		repository.InfraTenantFieldDeduplicator: func(t infraTenantUpdate) any { return t.Deduplicator },
		repository.InfraTenantFieldGrantedTo: func(t infraTenantUpdate) any {
			if t.GrantedToID == nil {
				return nil
			}
			return *t.GrantedToID
		},
		repository.InfraTenantFieldDefaultProvider: func(t infraTenantUpdate) any {
			id := defaultProviderID(t.DefaultProvider)
			if id == nil {
				return nil
			}
			return *id
		},
	},
}

type blockTemplateUpdate struct {
	domblock.BlockTemplate
	FormFields            []byte
	ValidatorType         string
	ValidatorDataSourceID *int64
	ValidatorPath         string
	ValidatorContext      []byte
}

var blockTemplateFieldResolver fieldResolver[blockTemplateUpdate, repository.BlockTemplateField] = fieldResolver[blockTemplateUpdate, repository.BlockTemplateField]{
	extractMapping: map[repository.BlockTemplateField]func(blockTemplateUpdate) any{
		repository.BlockTemplateFieldName:       func(t blockTemplateUpdate) any { return t.Name },
		repository.BlockTemplateFieldFormFields: func(t blockTemplateUpdate) any { return t.FormFields },
		repository.BlockTemplateFieldValidatorType: func(t blockTemplateUpdate) any {
			return t.ValidatorType
		},
		repository.BlockTemplateFieldValidatorDataSource: func(t blockTemplateUpdate) any {
			if t.ValidatorDataSourceID == nil {
				return nil
			}
			return *t.ValidatorDataSourceID
		},
		repository.BlockTemplateFieldValidatorPath:    func(t blockTemplateUpdate) any { return t.ValidatorPath },
		repository.BlockTemplateFieldValidatorContext: func(t blockTemplateUpdate) any { return t.ValidatorContext },
		repository.BlockTemplateFieldIaCDataSource: func(t blockTemplateUpdate) any {
			return t.Module.Source.ID
		},
		repository.BlockTemplateFieldIaCPath: func(t blockTemplateUpdate) any { return t.Module.Path },
	},
}

type blockUpdate struct {
	domblock.Block
	Values []byte
}

var blockFieldResolver fieldResolver[blockUpdate, repository.BlockField] = fieldResolver[blockUpdate, repository.BlockField]{
	extractMapping: map[repository.BlockField]func(blockUpdate) any{
		repository.BlockFieldName:               func(b blockUpdate) any { return b.Name },
		repository.BlockFieldValues:             func(b blockUpdate) any { return b.Values },
		repository.BlockFieldStatus:             func(b blockUpdate) any { return string(b.Status) },
		repository.BlockFieldRequiresValidation: func(b blockUpdate) any { return b.RequiresValidation },
	},
}
