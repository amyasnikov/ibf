package datasource

import (
	"maps"
	"reflect"
	"regexp"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/go-viper/mapstructure/v2"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

var gitBranchFormatRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,254}$`)

var dataSourceNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]+$`)

type LocalDataSource struct {
	ID   int64
	Name string
}

func (d LocalDataSource) TypeValues() map[string]any {
	return map[string]any{}
}

func (*LocalDataSource) UpdateTypeValues(map[string]any) (bool, error) {
	return false, nil
}

// PublicTypeValues renders type values without secrets. Local data sources have no type values.
func (d LocalDataSource) PublicTypeValues() map[string]any {
	return map[string]any{}
}

// SecretValues maps JSON Pointers of secret type values to their values. Local data sources have no secrets.
func (d LocalDataSource) SecretValues() map[string]any {
	return map[string]any{}
}

func mergeTypeValues(current, updates map[string]any) map[string]any {
	merged := maps.Clone(current)
	for key, value := range updates {
		if _, exists := current[key]; exists {
			merged[key] = value
		}
	}
	return merged
}

func (d LocalDataSource) validateName() error {
	if err := meta.ValidateFieldLength("name", d.Name, 1, 255); err != nil {
		return err
	}
	if d.Name == "." || d.Name == ".." {
		return meta.NewFieldError("name", "name must not be '.' or '..'")
	}
	if !dataSourceNameRe.MatchString(d.Name) {
		return meta.NewFieldError(
			"name",
			"name contains invalid characters; allowed: A-Z a-z 0-9 . _ -",
		)
	}
	return nil
}

func (d *LocalDataSource) Validate() error {
	errs := meta.NewEntityValidationError("Data Source")
	if err := d.validateName(); err != nil {
		errs.AddError(err)
	}
	return errs.Err()
}

type GitDataSource struct {
	LocalDataSource
	URL             string   `json:"url"`
	Branch          string   `json:"branch"`
	Username        string   `json:"username"`
	Password        string   `json:"password"`
	IncludePatterns []string `json:"include_patterns"`
}

func (d *GitDataSource) TypeValues() map[string]any {
	return map[string]any{
		"url":              d.URL,
		"branch":           d.Branch,
		"username":         d.Username,
		"password":         d.Password,
		"include_patterns": d.IncludePatterns,
	}
}

func (d *GitDataSource) UpdateTypeValues(updates map[string]any) (bool, error) {
	current := d.TypeValues()
	values := mergeTypeValues(current, updates)
	updated := GitDataSource{LocalDataSource: d.LocalDataSource}
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		TagName:   "json",
		Result:    &updated,
		MatchName: func(mapKey, fieldName string) bool { return mapKey == fieldName },
	})
	if err != nil {
		return false, err
	}
	if err := decoder.Decode(values); err != nil {
		return false, dataSourceDecodeError(err)
	}
	_, secretSubmitted := updates["password"]
	if !secretSubmitted && reflect.DeepEqual(current, updated.TypeValues()) {
		return false, nil
	}
	*d = updated
	return true, nil
}

// PublicTypeValues renders type values without the password.
func (d *GitDataSource) PublicTypeValues() map[string]any {
	typeValues := d.TypeValues()
	delete(typeValues, "password")
	return typeValues
}

// SecretValues maps the JSON Pointer of the password to its value.
func (d *GitDataSource) SecretValues() map[string]any {
	secrets := map[string]any{}
	if d.Password != "" {
		secrets["/type_values/password"] = d.Password
	}
	return secrets
}

func (d *GitDataSource) validateURL() error {
	if err := meta.ValidateFieldLength("url", d.URL, 1, 255); err != nil {
		return err
	}
	if !strings.HasPrefix(d.URL, "https://") && !strings.HasPrefix(d.URL, "http://") {
		return meta.NewFieldError("url", "url must start with http:// or https://")
	}
	return nil
}

func (d *GitDataSource) validateBranch() error {
	if err := meta.ValidateFieldLength("branch", d.Branch, 1, 255); err != nil {
		return err
	}
	invalidFormatError := meta.NewFieldError("branch", "field has invalid format")
	if strings.HasPrefix(d.Branch, "-") {
		return invalidFormatError
	}
	if strings.Contains(d.Branch, "..") {
		return invalidFormatError
	}
	if strings.Contains(d.Branch, "//") {
		return invalidFormatError
	}
	if strings.HasSuffix(d.Branch, "/") {
		return invalidFormatError
	}
	if strings.HasPrefix(d.Branch, ".") || strings.Contains(d.Branch, "/.") {
		return invalidFormatError
	}
	if strings.Contains(d.Branch, ".lock") {
		parts := strings.SplitSeq(d.Branch, "/")
		for part := range parts {
			if strings.HasSuffix(part, ".lock") {
				return invalidFormatError
			}
		}
	}
	if !gitBranchFormatRe.MatchString(d.Branch) {
		return invalidFormatError
	}
	return nil
}

func (d *GitDataSource) validateUsernamePassword() error {
	if d.Username == "" && d.Password != "" {
		return meta.NewFieldError("username", "field is required if password is provided")
	}
	return nil
}

func (d *GitDataSource) Validate() error {
	errs := meta.NewEntityValidationError("Data Source")
	if err := d.validateURL(); err != nil {
		errs.AddError(err)
	}
	if err := d.validateBranch(); err != nil {
		errs.AddError(err)
	}
	if err := d.validateName(); err != nil {
		errs.AddError(err)
	}
	if err := d.validateUsernamePassword(); err != nil {
		errs.AddError(err)
	}
	return errs.Err()
}

func (d *GitDataSource) ShouldInclude(path string) bool {
	for _, pattern := range d.IncludePatterns {
		if match, err := doublestar.Match(pattern, path); err == nil && match {
			return true
		}
	}
	return false
}
