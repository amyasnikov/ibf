package datasource

import (
	"errors"
	"fmt"
	"time"
)

type GenericDataSource struct {
	ID         int64
	Name       string
	Type       DataSourceType
	TypeValues map[string]any //snake case keys
	LastSynced time.Time
}

func (d GenericDataSource) AsLocalDataSource() (LocalDataSource, error) {
	localPath, err := d.getStringOptional("local_path")
	if err != nil {
		return LocalDataSource{}, err
	}
	return LocalDataSource{
		ID:         d.ID,
		Name:       d.Name,
		LastSynced: d.LastSynced,
		LocalPath:  localPath,
	}, nil
}

func (d GenericDataSource) AsGitDataSource() (GitDataSource, error) {
	if d.Type != DataSourceTypeGit {
		return GitDataSource{}, fmt.Errorf("data source type is %q, not %q", d.Type, DataSourceTypeGit)
	}
	errs := []error{}
	local, err := d.AsLocalDataSource()
	errs = append(errs, err)
	url, err := d.getStringRequired("url")
	errs = append(errs, err)
	branch, err := d.getStringRequired("branch")
	errs = append(errs, err)
	username, err := d.getStringOptional("username")
	errs = append(errs, err)
	password, err := d.getStringOptional("password")
	errs = append(errs, err)
	includePatterns, err := d.getStringSliceOptional("include_patterns")
	errs = append(errs, err)
	if finalErr := errors.Join(errs...); finalErr != nil {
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

func (d GenericDataSource) getStringRequired(key string) (string, error) {
	if d.TypeValues == nil {
		return "", fmt.Errorf("type_values.%s is required", key)
	}
	v, ok := d.TypeValues[key]
	if !ok || v == nil {
		return "", fmt.Errorf("type_values.%s is required", key)
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("type_values.%s must be a string", key)
	}
	if s == "" {
		return "", fmt.Errorf("type_values.%s is required", key)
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
		return "", fmt.Errorf("type_values.%s must be a string", key)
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
				return nil, fmt.Errorf("type_values.%s items must be strings", key)
			}
			out = append(out, s)
		}
		return out, nil
	}

	if raw, ok := v.([]string); ok {
		return raw, nil
	}

	return nil, errors.New("type_values." + key + " must be an array of strings")
}
