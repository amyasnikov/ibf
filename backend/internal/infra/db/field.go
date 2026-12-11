package db

import (
	"fmt"
	"strings"

	domblock "github.com/amyasnikov/ibf/internal/domain/block"
	"github.com/amyasnikov/ibf/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/domain/team"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type field interface {
	~string
}

type fieldResolver[D any, F field] struct {
	extractMapping map[F]func(D) (any, error)
}

func withNilError[D any](fn func(D) any) func(D) (any, error) {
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

// resolvers for each domain model

var userFieldResolver fieldResolver[user.User, repository.UserField] = fieldResolver[user.User, repository.UserField]{
	extractMapping: map[repository.UserField]func(user.User) (any, error){
		repository.UserFieldEmail:       withNilError(func(u user.User) any { return u.Email }),
		repository.UserFieldPassword:    withNilError(func(u user.User) any { return u.PasswordHash }),
		repository.UserFieldIsSuperuser: withNilError(func(u user.User) any { return u.IsSuperuser }),
	},
}

var teamFieldResolver fieldResolver[team.Team, repository.TeamField] = fieldResolver[team.Team, repository.TeamField]{
	extractMapping: map[repository.TeamField]func(team.Team) (any, error){
		repository.TeamFieldShortName:        withNilError(func(t team.Team) any { return t.ShortName }),
		repository.TeamFieldFullName:         withNilError(func(t team.Team) any { return t.FullName }),
		repository.TeamFieldAllowCreateInfra: withNilError(func(t team.Team) any { return t.AllowCreateInfra }),
	},
}

var dataFileFieldResolver fieldResolver[datasource.DataFile, repository.DataFileField] = fieldResolver[datasource.DataFile, repository.DataFileField]{
	extractMapping: map[repository.DataFileField]func(datasource.DataFile) (any, error){
		repository.DataFileFieldPath:     withNilError(func(df datasource.DataFile) any { return df.Path }),
		repository.DataFileFieldData:     withNilError(func(df datasource.DataFile) any { return df.Data }),
		repository.DataFileFieldChecksum: withNilError(func(df datasource.DataFile) any { return df.Checksum }),
	},
}

var dataSourceFieldResolver fieldResolver[datasource.GenericDataSource, repository.DataSourceField] = fieldResolver[datasource.GenericDataSource, repository.DataSourceField]{
	extractMapping: map[repository.DataSourceField]func(datasource.GenericDataSource) (any, error){
		repository.DataSourceFieldName: withNilError(func(gds datasource.GenericDataSource) any { return gds.Name }),
		repository.DataSourceFieldTypeValues: withNilError(func(gds datasource.GenericDataSource) any {
			return normalizeTypeValues(gds.TypeValues)
		}),
	},
}

var providerTypeFieldResolver fieldResolver[domainprovider.ProviderType, repository.ProviderTypeField] = fieldResolver[domainprovider.ProviderType, repository.ProviderTypeField]{
	extractMapping: map[repository.ProviderTypeField]func(domainprovider.ProviderType) (any, error){
		repository.ProviderTypeFieldVersion: withNilError(
			func(pt domainprovider.ProviderType) any { return pt.Version },
		),
		repository.ProviderTypeFieldSchema: withNilError(
			func(pt domainprovider.ProviderType) any { return schemaBytes(pt.Schema) },
		),
		repository.ProviderTypeFieldDefaultValues: func(pt domainprovider.ProviderType) (any, error) {
			return providerValuesBytes(pt.DefaultValues)
		},
		repository.ProviderTypeFieldSecretOverrides: withNilError(
			func(pt domainprovider.ProviderType) any { return pt.SecretOverrides },
		),
		repository.ProviderTypeFieldSyncRule: withNilError(
			func(pt domainprovider.ProviderType) any { return pt.SyncRule },
		),
	},
}

var providerFieldResolver fieldResolver[domainprovider.Provider, repository.ProviderField] = fieldResolver[domainprovider.Provider, repository.ProviderField]{
	extractMapping: map[repository.ProviderField]func(domainprovider.Provider) (any, error){
		repository.ProviderFieldValues: func(p domainprovider.Provider) (any, error) {
			return providerValuesBytes(p.Values)
		},
		repository.ProviderFieldManagedBySync: withNilError(
			func(p domainprovider.Provider) any { return p.ManagedBySync },
		),
	},
}

var infraFieldResolver fieldResolver[domaininfra.Infra, repository.InfraField] = fieldResolver[domaininfra.Infra, repository.InfraField]{
	extractMapping: map[repository.InfraField]func(domaininfra.Infra) (any, error){
		repository.InfraFieldTeamID:      withNilError(func(i domaininfra.Infra) any { return i.Team.ID }),
		repository.InfraFieldName:        withNilError(func(i domaininfra.Infra) any { return i.Name }),
		repository.InfraFieldDescription: withNilError(func(i domaininfra.Infra) any { return i.Description }),
		repository.InfraFieldExecutable:  withNilError(func(i domaininfra.Infra) any { return i.Executable }),
		repository.InfraFieldType:        withNilError(func(i domaininfra.Infra) any { return i.Type }),
		repository.InfraFieldDedupLength: withNilError(func(i domaininfra.Infra) any { return i.DedupLength }),
		repository.InfraFieldProviderSyncDataSource: withNilError(
			func(i domaininfra.Infra) any { return i.ProviderSyncDataSource.IDPtr() },
		),
	},
}

var infraScopeFieldResolver fieldResolver[domaininfra.InfraScope, repository.InfraScopeField] = fieldResolver[domaininfra.InfraScope, repository.InfraScopeField]{
	extractMapping: map[repository.InfraScopeField]func(domaininfra.InfraScope) (any, error){
		repository.InfraScopeFieldName: withNilError(func(t domaininfra.InfraScope) any { return t.Name }),
		repository.InfraScopeFieldDeduplicator: withNilError(func(t domaininfra.InfraScope) any {
			return t.Deduplicator
		}),
		repository.InfraScopeFieldGrantedTo: withNilError(func(t domaininfra.InfraScope) any {
			return t.GrantedTo.IDPtr()
		}),
		repository.InfraScopeFieldDefaultProvider: withNilError(func(t domaininfra.InfraScope) any {
			return defaultProviderID(t.DefaultProvider)
		}),
		repository.InfraScopeFieldState: withNilError(func(t domaininfra.InfraScope) any {
			return valuesBytes(t.State)
		}),
	},
}

var jobFieldResolver fieldResolver[domainjob.Job, repository.JobField] = fieldResolver[domainjob.Job, repository.JobField]{
	extractMapping: map[repository.JobField]func(domainjob.Job) (any, error){
		repository.JobFieldStatus:     withNilError(func(j domainjob.Job) any { return j.Status }),
		repository.JobFieldLogs:       withNilError(func(j domainjob.Job) any { return j.Logs }),
		repository.JobFieldStartedAt:  withNilError(func(j domainjob.Job) any { return j.StartedAt }),
		repository.JobFieldFinishedAt: withNilError(func(j domainjob.Job) any { return j.FinishedAt }),
		repository.JobFieldOutput: withNilError(func(j domainjob.Job) any {
			return normalizeJobOutput(j.Output)
		}),
	},
}

var blockTemplateFieldResolver fieldResolver[domblock.BlockTemplate, repository.BlockTemplateField] = fieldResolver[domblock.BlockTemplate, repository.BlockTemplateField]{
	extractMapping: map[repository.BlockTemplateField]func(domblock.BlockTemplate) (any, error){
		repository.BlockTemplateFieldName: withNilError(func(t domblock.BlockTemplate) any { return t.Name }),
		repository.BlockTemplateFieldFormFields: func(t domblock.BlockTemplate) (any, error) {
			return blockTemplateFieldsBytes(t.FormFields)
		},
		repository.BlockTemplateFieldValidatorType: withNilError(func(t domblock.BlockTemplate) any {
			if t.Validator == nil {
				return ""
			}
			return string(t.Validator.GetType())
		}),
		repository.BlockTemplateFieldValidatorDataSource: withNilError(func(t domblock.BlockTemplate) any {
			if t.Validator == nil {
				return nil
			}
			return t.Validator.GetDataSource().ID
		}),
		repository.BlockTemplateFieldValidatorPath: withNilError(func(t domblock.BlockTemplate) any {
			if t.Validator == nil {
				return ""
			}
			return t.Validator.GetPath()
		}),
		repository.BlockTemplateFieldValidatorContext: func(t domblock.BlockTemplate) (any, error) {
			return blockTemplateValidatorContextBytes(t.Validator)
		},
		repository.BlockTemplateFieldIaCDataSource: withNilError(
			func(t domblock.BlockTemplate) any { return t.Module.Source.ID },
		),
		repository.BlockTemplateFieldIaCPath: withNilError(
			func(t domblock.BlockTemplate) any { return t.Module.Path },
		),
	},
}

var blockFieldResolver fieldResolver[domblock.Block, repository.BlockField] = fieldResolver[domblock.Block, repository.BlockField]{
	extractMapping: map[repository.BlockField]func(domblock.Block) (any, error){
		repository.BlockFieldName: withNilError(func(b domblock.Block) any { return b.Name }),
		repository.BlockFieldValues: func(b domblock.Block) (any, error) {
			return blockValuesBytes(b.Values)
		},
		repository.BlockFieldStatus: withNilError(func(b domblock.Block) any { return string(b.Status) }),
		repository.BlockFieldOutputs: func(b domblock.Block) (any, error) {
			return blockValuesBytes(b.Outputs)
		},
	},
}
