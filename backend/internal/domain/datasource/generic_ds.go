package datasource

import (
	"fmt"
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type GenericDataSource struct {
	ID         int64
	Name       string
	Type       DataSourceType
	TypeValues map[string]any // snake case keys
	Syncable   bool
}

var gitTypeValueKeys = map[string]struct{}{
	"url":              {},
	"branch":           {},
	"username":         {},
	"password":         {},
	"include_patterns": {},
	"last_synced":      {},
}

// SetIsSyncing derives the Syncable flag from the given is_syncing DB value.
func (d *GenericDataSource) SetIsSyncing(isSyncing bool) {
	d.Syncable = d.Type != DataSourceTypeLocal && !isSyncing
}

func (d GenericDataSource) AsLocalDataSource() (LocalDataSource, error) {
	if d.Type != DataSourceTypeLocal {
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
		ID:        d.ID,
		Name:      d.Name,
		LocalPath: "",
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
		ID:        d.ID,
		Name:      d.Name,
		LocalPath: "",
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
	lastSynced, err := d.getTimeOptional("last_synced")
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
		LastSynced:      lastSynced,
		IsSyncing:       !d.Syncable,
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

func (d GenericDataSource) getTimeOptional(key string) (*time.Time, error) {
	if d.TypeValues == nil {
		return nil, nil
	}
	v, ok := d.TypeValues[key]
	if !ok || v == nil {
		return nil, nil
	}
	if t, ok := v.(*time.Time); ok {
		return t, nil
	}
	if t, ok := v.(time.Time); ok {
		return &t, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, meta.NewFieldError("type_values."+key, "must be a timestamp string")
	}
	if s == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, meta.NewFieldError("type_values."+key, "must be RFC3339 timestamp")
	}
	return &parsed, nil
}
