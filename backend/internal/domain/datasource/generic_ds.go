package datasource

import (
	"fmt"
	"maps"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type GenericDataSource struct {
	ID          int64
	Name        string
	Type        DataSourceType
	TypeValues  map[string]any // snake case keys
	LockedByJob meta.Link
}

func (d GenericDataSource) IsLocal() bool {
	return d.Type == DataSourceTypeLocal
}

func (d GenericDataSource) IsSyncable() bool {
	return d.CheckIfSyncable() == nil
}

func (d GenericDataSource) CheckIfSyncable() error {
	if d.IsLocal() {
		return meta.NewEntityValErrorGeneral("Data Source", "local data sources cannot be synced")
	}
	if !d.LockedByJob.IsEmpty() {
		return meta.LockedError(meta.EntityTypeDataSource, d.ID, d.LockedByJob)
	}
	return nil
}

var gitTypeValueKeys = map[string]struct{}{
	"url":              {},
	"branch":           {},
	"username":         {},
	"password":         {},
	"include_patterns": {},
}

// secretTypeValueKeys lists the type values that must never leave the service in plain form.
var secretTypeValueKeys = []string{"password"}

// Snapshot returns the audit representation of the data source without secret type values.
func (d GenericDataSource) Snapshot() (any, error) {
	typeValues := d.PublicTypeValues()
	return struct {
		Name       string         `json:"name"`
		Type       DataSourceType `json:"type"`
		TypeValues map[string]any `json:"type_values"`
	}{
		Name:       d.Name,
		Type:       d.Type,
		TypeValues: typeValues,
	}, nil
}

func (d GenericDataSource) PublicTypeValues() map[string]any {
	typeValues := maps.Clone(d.TypeValues)
	for _, key := range secretTypeValueKeys {
		delete(typeValues, key)
	}
	if d.Type == DataSourceTypeREST {
		if headers, ok := typeValues["headers"].([]any); ok {
			redacted := make([]any, len(headers))
			for i, raw := range headers {
				header, ok := raw.(map[string]any)
				if !ok {
					redacted[i] = raw
					continue
				}
				header = maps.Clone(header)
				if secret, _ := header["secret"].(bool); secret {
					delete(header, "value")
				}
				redacted[i] = header
			}
			typeValues["headers"] = redacted
		}
	}
	if typeValues == nil {
		typeValues = map[string]any{}
	}
	return typeValues
}

// SecretValues maps JSON Pointers of present secret type values to their values.
func (d GenericDataSource) SecretValues() (map[string]any, error) {
	secrets := map[string]any{}
	for _, key := range secretTypeValueKeys {
		if value := d.TypeValues[key]; value != nil && value != "" {
			secrets["/type_values/"+key] = value
		}
	}
	if d.Type == DataSourceTypeREST {
		headers, _ := d.TypeValues["headers"].([]any)
		for i, raw := range headers {
			header, _ := raw.(map[string]any)
			if secret, _ := header["secret"].(bool); secret {
				if value, exists := header["value"]; exists {
					secrets[fmt.Sprintf("/type_values/headers/%d/value", i)] = value
				}
			}
		}
	}
	return secrets, nil
}

func (d GenericDataSource) GetID() int64             { return d.ID }
func (d GenericDataSource) GetName() string          { return d.Name }
func (d GenericDataSource) GetType() meta.EntityType { return meta.EntityTypeDataSource }

func (d GenericDataSource) AsLink() meta.Link {
	if d.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: d.ID, Name: d.Name}
}

func (d GenericDataSource) AsLocalDataSource() (LocalDataSource, error) {
	if !d.IsLocal() {
		return LocalDataSource{}, fmt.Errorf(
			"data source type is %v, not %v",
			d.Type,
			DataSourceTypeLocal,
		)
	}
	if len(d.TypeValues) > 0 {
		return LocalDataSource{}, meta.NewEntityValErrorField(
			"Data Source",
			"type_values",
			"must be empty for local data source",
		)
	}
	return LocalDataSource{
		ID:   d.ID,
		Name: d.Name,
	}, nil
}

func (d *GenericDataSource) Validate() error {
	switch d.Type {
	case DataSourceTypeLocal:
		local, err := d.AsLocalDataSource()
		if err != nil {
			return err
		}
		err = local.Validate()
		if err != nil {
			return err
		}
		d.TypeValues = local.TypeValues()
		return nil
	case DataSourceTypeGit:
		git, err := d.AsGitDataSource()
		if err != nil {
			return err
		}
		err = git.Validate()
		if err != nil {
			return err
		}
		d.TypeValues = git.TypeValues()
		return nil
	case DataSourceTypeREST:
		rest, err := d.AsRESTDataSource()
		if err != nil {
			return err
		}
		if err := rest.Validate(); err != nil {
			return err
		}
		d.TypeValues = rest.TypeValues()
		return nil
	default:
		return fmt.Errorf("invalid datasource type %q", d.Type)
	}
}

func (d GenericDataSource) AsGitDataSource() (GitDataSource, error) {
	if d.Type != DataSourceTypeGit {
		return GitDataSource{}, fmt.Errorf(
			"data source type is %v, not %v",
			d.Type,
			DataSourceTypeGit,
		)
	}
	if err := d.validateGitTypeValues(); err != nil {
		return GitDataSource{}, err
	}
	errs := meta.NewEntityValidationError("Data Source")
	local := LocalDataSource{
		ID:   d.ID,
		Name: d.Name,
	}
	url, err := d.getStringRequired("url")
	errs.AddError(err)
	branch, err := d.getStringRequired("branch")
	errs.AddError(err)
	username, err := d.getStringOptional("username")
	errs.AddError(err)
	password, err := d.getStringOptional("password")
	errs.AddError(err)
	includePatterns, err := d.getStringSliceOptional("include_patterns")
	errs.AddError(err)
	if finalErr := errs.Err(); finalErr != nil {
		return GitDataSource{}, finalErr
	}
	ds := GitDataSource{
		LocalDataSource: local,
		URL:             url,
		Branch:          branch,
		Username:        username,
		Password:        password,
		IncludePatterns: includePatterns,
	}
	return ds, nil
}

func (d GenericDataSource) validateGitTypeValues() error {
	for key := range d.TypeValues {
		if _, ok := gitTypeValueKeys[key]; !ok {
			return meta.NewEntityValErrorField("Data Source", "type_values."+key, "field is not allowed")
		}
	}
	return nil
}

func (d GenericDataSource) getStringRequired(key string) (string, error) {
	if d.TypeValues == nil {
		return "", meta.NewFieldError("type_values."+key, "is required")
	}
	v, ok := d.TypeValues[key]
	if !ok || v == nil {
		return "", meta.NewFieldError("type_values."+key, "is required")
	}
	s, ok := v.(string)
	if !ok {
		return "", meta.NewFieldError("type_values."+key, "must be a string")
	}
	if s == "" {
		return "", meta.NewFieldError("type_values."+key, "is required")
	}
	return s, nil
}

func (d GenericDataSource) getStringOptional(key string) (string, error) {
	if d.TypeValues == nil {
		return "", nil
	}
	v, ok := d.TypeValues[key]
	if !ok || v == nil {
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", meta.NewFieldError("type_values."+key, "must be a string")
	}
	return s, nil
}

func (d GenericDataSource) getStringSliceOptional(key string) ([]string, error) {
	if d.TypeValues == nil {
		return nil, nil
	}
	v, ok := d.TypeValues[key]
	if !ok || v == nil {
		return nil, nil
	}

	// Common case when unmarshalling JSON into map[string]any.
	if raw, ok := v.([]any); ok {
		out := make([]string, 0, len(raw))
		for _, item := range raw {
			if item == nil {
				continue
			}
			s, ok := item.(string)
			if !ok {
				return nil, meta.NewFieldError("type_values."+key, "items must be strings")
			}
			out = append(out, s)
		}
		return out, nil
	}

	if raw, ok := v.([]string); ok {
		return raw, nil
	}

	return nil, meta.NewFieldError("type_values."+key, "must be an array of strings")
}
