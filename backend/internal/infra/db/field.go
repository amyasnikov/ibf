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

type field interface {
	~string
}

type fieldResolver[D any, F field] struct {
	extractMapping map[F]func(D) (any, error)
}

func fieldValue[D any](fn func(D) any) func(D) (any, error) {
	return func(obj D) (any, error) {
		return fn(obj), nil
	}
}

func (r *fieldResolver[D, F]) getValue(obj D, field F) (any, error) {
	fn, ok := r.extractMapping[field]
	if !ok {
		return nil, fmt.Errorf("cannot extract field %s from %T, no mapping configured", field, obj)
	}
	return fn(obj)
}

// arg numbers start from $2
func (r *fieldResolver[D, F]) getSQL(obj D, fields []F) (string, []any, error) {
	setClauses := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields))
	for i, field := range fields {
		value, err := r.getValue(obj, field)
		if err != nil {
			return "", nil, err
		}
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", string(field), i+2))
		args = append(args, value)
	}
	return strings.Join(setClauses, ", "), args, nil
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
	extractMapping: map[repository.UserField]func(user.User) (any, error){
		repository.UserFieldEmail:       fieldValue(func(u user.User) any { return u.Email }),
		repository.UserFieldPassword:    fieldValue(func(u user.User) any { return u.PasswordHash }),
		repository.UserFieldIsSuperuser: fieldValue(func(u user.User) any { return u.IsSuperuser }),
	},
}

var teamFieldResolver fieldResolver[team.Team, repository.TeamField] = fieldResolver[team.Team, repository.TeamField]{
	extractMapping: map[repository.TeamField]func(team.Team) (any, error){
		repository.TeamFieldShortName: fieldValue(func(t team.Team) any { return t.ShortName }),
		repository.TeamFieldFullName:  fieldValue(func(t team.Team) any { return t.FullName }),
	},
}

var dataFileFieldResolver fieldResolver[datasource.DataFile, repository.DataFileField] = fieldResolver[datasource.DataFile, repository.DataFileField]{
	extractMapping: map[repository.DataFileField]func(datasource.DataFile) (any, error){
		repository.DataFileFieldPath:     fieldValue(func(df datasource.DataFile) any { return df.Path }),
		repository.DataFileFieldData:     fieldValue(func(df datasource.DataFile) any { return df.Data }),
		repository.DataFileFieldChecksum: fieldValue(func(df datasource.DataFile) any { return df.Checksum }),
	},
}

var dataSourceFieldResolver fieldResolver[datasource.GenericDataSource, repository.DataSourceField] = fieldResolver[datasource.GenericDataSource, repository.DataSourceField]{
	extractMapping: map[repository.DataSourceField]func(datasource.GenericDataSource) (any, error){
		repository.DataSourceFieldName: fieldValue(func(gds datasource.GenericDataSource) any { return gds.Name }),
		repository.DataSourceFieldTypeValues: fieldValue(func(gds datasource.GenericDataSource) any {
			return normalizeTypeValues(gds.TypeValues)
		}),
	},
}

var providerTypeFieldResolver fieldResolver[domainprovider.ProviderType, repository.ProviderTypeField] = fieldResolver[domainprovider.ProviderType, repository.ProviderTypeField]{
	extractMapping: map[repository.ProviderTypeField]func(domainprovider.ProviderType) (any, error){
		repository.ProviderTypeFieldVersion: fieldValue(func(pt domainprovider.ProviderType) any { return pt.Version }),
		repository.ProviderTypeFieldSchema: fieldValue(
			func(pt domainprovider.ProviderType) any { return schemaBytes(pt.Schema) },
		),
		repository.ProviderTypeFieldSchemaIsSyncing: fieldValue(func(pt domainprovider.ProviderType) any {
			return pt.SchemaIsSyncing
		}),
	},
}

var providerFieldResolver fieldResolver[domainprovider.Provider, repository.ProviderField] = fieldResolver[domainprovider.Provider, repository.ProviderField]{
	extractMapping: map[repository.ProviderField]func(domainprovider.Provider) (any, error){
		repository.ProviderFieldName: fieldValue(func(p domainprovider.Provider) any { return p.Name }),
		repository.ProviderFieldValues: fieldValue(
			func(p domainprovider.Provider) any { return valuesBytes(p.Values) },
		),
	},
}

type infraUpdate struct {
	domaininfra.Infra
	TeamID int64
}

var infraFieldResolver fieldResolver[infraUpdate, repository.InfraField] = fieldResolver[infraUpdate, repository.InfraField]{
	extractMapping: map[repository.InfraField]func(infraUpdate) (any, error){
		repository.InfraFieldTeamID:        fieldValue(func(i infraUpdate) any { return i.TeamID }),
		repository.InfraFieldName:          fieldValue(func(i infraUpdate) any { return i.Name }),
		repository.InfraFieldDescription:   fieldValue(func(i infraUpdate) any { return i.Description }),
		repository.InfraFieldExecutable:    fieldValue(func(i infraUpdate) any { return i.Executable }),
		repository.InfraFieldType:          fieldValue(func(i infraUpdate) any { return i.Type }),
		repository.InfraFieldDedupIsSuffix: fieldValue(func(i infraUpdate) any { return i.DedupIsSuffix }),
		repository.InfraFieldDedupLength:   fieldValue(func(i infraUpdate) any { return i.DedupLength }),
	},
}

type infraTenantUpdate struct {
	domaininfra.InfraTenant
	GrantedToID *int64
}

var infraTenantFieldResolver fieldResolver[infraTenantUpdate, repository.InfraTenantField] = fieldResolver[infraTenantUpdate, repository.InfraTenantField]{
	extractMapping: map[repository.InfraTenantField]func(infraTenantUpdate) (any, error){
		repository.InfraTenantFieldName: fieldValue(func(t infraTenantUpdate) any { return t.Name }),
		repository.InfraTenantFieldDeduplicator: fieldValue(func(t infraTenantUpdate) any {
			return t.Deduplicator
		}),
		repository.InfraTenantFieldGrantedTo: func(t infraTenantUpdate) (any, error) {
			if t.GrantedToID == nil {
				return nil, nil
			}
			return *t.GrantedToID, nil
		},
		repository.InfraTenantFieldDefaultProvider: func(t infraTenantUpdate) (any, error) {
			id := defaultProviderID(t.DefaultProvider)
			if id == nil {
				return nil, nil
			}
			return *id, nil
		},
	},
}

var blockTemplateFieldResolver fieldResolver[domblock.BlockTemplate, repository.BlockTemplateField] = fieldResolver[domblock.BlockTemplate, repository.BlockTemplateField]{
	extractMapping: map[repository.BlockTemplateField]func(domblock.BlockTemplate) (any, error){
		repository.BlockTemplateFieldName: fieldValue(func(t domblock.BlockTemplate) any { return t.Name }),
		repository.BlockTemplateFieldFormFields: func(t domblock.BlockTemplate) (any, error) {
			return blockTemplateFieldsBytes(t.FormFields)
		},
		repository.BlockTemplateFieldValidatorType: func(t domblock.BlockTemplate) (any, error) {
			if t.Validator == nil {
				return "", nil
			}
			return string(t.Validator.GetType()), nil
		},
		repository.BlockTemplateFieldValidatorDataSource: func(t domblock.BlockTemplate) (any, error) {
			if t.Validator == nil {
				return nil, nil
			}
			return t.Validator.GetDataSource().ID, nil
		},
		repository.BlockTemplateFieldValidatorPath: func(t domblock.BlockTemplate) (any, error) {
			if t.Validator == nil {
				return "", nil
			}
			return t.Validator.GetPath(), nil
		},
		repository.BlockTemplateFieldValidatorContext: func(t domblock.BlockTemplate) (any, error) {
			return blockTemplateValidatorContextBytes(t.Validator)
		},
		repository.BlockTemplateFieldIaCDataSource: fieldValue(
			func(t domblock.BlockTemplate) any { return t.Module.Source.ID },
		),
		repository.BlockTemplateFieldIaCPath: fieldValue(
			func(t domblock.BlockTemplate) any { return t.Module.Path },
		),
	},
}

var blockFieldResolver fieldResolver[domblock.Block, repository.BlockField] = fieldResolver[domblock.Block, repository.BlockField]{
	extractMapping: map[repository.BlockField]func(domblock.Block) (any, error){
		repository.BlockFieldName: fieldValue(func(b domblock.Block) any { return b.Name }),
		repository.BlockFieldValues: func(b domblock.Block) (any, error) {
			return blockValuesBytes(b.Values)
		},
		repository.BlockFieldStatus:             fieldValue(func(b domblock.Block) any { return string(b.Status) }),
		repository.BlockFieldRequiresValidation: fieldValue(func(b domblock.Block) any { return b.RequiresValidation }),
	},
}
