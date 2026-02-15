package datasource

import (
	"regexp"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

var gitBranchFormatRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,254}$`)

var dataSourceNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]+$`)

type LocalDataSource struct {
	ID        int64
	Name      string
	LocalPath string // path to the local directory where the data source is written down
}

func (d LocalDataSource) IsWrittenDown() bool {
	return d.LocalPath != ""
}

func (d LocalDataSource) TypeValues() map[string]any {
	return map[string]any{}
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
	URL             string
	Branch          string
	Username        string
	Password        string
	IncludePatterns []string
	LastSynced      *time.Time
	IsSyncing       bool
}

func (d *GitDataSource) TypeValues() map[string]any {
	return map[string]any{
		"url":              d.URL,
		"branch":           d.Branch,
		"username":         d.Username,
		"password":         d.Password,
		"include_patterns": d.IncludePatterns,
		"last_synced":      d.LastSynced,
	}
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
		parts := strings.Split(d.Branch, "/")
		for _, part := range parts {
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
