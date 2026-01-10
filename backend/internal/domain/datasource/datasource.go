package datasource

import (
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var gitBranchFormatRe = regexp.MustCompile(
	`^(?!-)(?!.*\.\.)(?!.*//)(?!.*\/$)(?!.*(?:^|/)\.)(?!.*\.(?:/|$))(?!.*(?:^|/)[^/]*\.lock(?:/|$))[A-Za-z0-9][A-Za-z0-9._/-]{0,254}$`,
)

var dataSourceNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]+$`)

type LocalDataSource struct {
	ID         int64
	Name       string
	LastSynced time.Time
	LocalPath  string // path to the local directory where the data source is written down
}

func (d LocalDataSource) IsWrittenDown() bool {
	return d.LocalPath != ""
}

func (d LocalDataSource) SyncAvailable() bool {
	return false
}

type GitDataSource struct {
	LocalDataSource
	URL             string
	Branch          string
	Username        string
	Password        string
	IncludePatterns []string
}

func (d GitDataSource) SyncAvailable() bool {
	return true
}

func (d GitDataSource) validateURL() error {
	if d.URL == "" {
		return errors.New("URL is required")
	}
	if !strings.HasPrefix(d.URL, "https://") && !strings.HasPrefix(d.URL, "http://") {
		return errors.New("URL must start with http:// or https://")
	}
	return nil
}

func (d GitDataSource) validateBranch() error {
	if d.Branch == "" {
		return errors.New("Branch is required")
	}
	if len(d.Branch) > 255 {
		return errors.New("Branch must be less than 255 characters")
	}
	if !gitBranchFormatRe.MatchString(d.Branch) {
		return errors.New("Branch has invalid format")
	}
	return nil
}

func (d GitDataSource) ValidateName() error {
	if d.Name == "" {
		return errors.New("Name is required")
	}
	if len(d.Name) > 255 {
		return errors.New("Name must be less than 255 characters")
	}
	if d.Name == "." || d.Name == ".." {
		return errors.New("Name must not be '.' or '..'")
	}
	if !dataSourceNameRe.MatchString(d.Name) {
		return errors.New("Name contains invalid characters; allowed: A-Z a-z 0-9 . _ -")
	}
	return nil
}

func (d GitDataSource) validateUsernamePassword() error {
	if d.Username == "" && d.Password != "" {
		return errors.New("username is required if password is provided")
	}
	return nil
}

func (d GitDataSource) Validate() error {
	if err := d.validateURL(); err != nil {
		return err
	}
	if err := d.validateBranch(); err != nil {
		return err
	}
	if err := d.ValidateName(); err != nil {
		return err
	}
	if err := d.validateUsernamePassword(); err != nil {
		return err
	}
	return nil
}

func (d GitDataSource) ShouldInclude(path string) bool {
	for _, pattern := range d.IncludePatterns {
		if match, err := filepath.Match(pattern, path); err == nil && match {
			return true
		}
	}
	return false
}
