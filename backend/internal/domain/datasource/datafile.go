package datasource

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/amyasnikov/ibf/internal/domain/filevalidation"
	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type ContentsValidatorType string

const (
	ContentsValidatorNone       ContentsValidatorType = "none"
	ContentsValidatorJSValidate ContentsValidatorType = "js_validate"
)

type DataFile struct {
	ID                int64
	Path              string
	Data              []byte
	Checksum          string
	ContentsValidator CodeValidator
}

func (d *DataFile) validatePath() error {
	path := filepath.Clean(d.Path)
	if err := meta.ValidateFieldLength("path", path, 1, 255); err != nil {
		return err
	}
	if path == "." {
		return meta.NewFieldError("path", "path cannot be the current directory")
	}
	if !filepath.IsLocal(path) {
		return meta.NewFieldError("path", "path must be relative and stay within the data source")
	}
	d.Path = path
	return nil
}

// Snapshot returns the audit representation of the data file. Contents are omitted; the checksum stands for them.
func (d DataFile) Snapshot() (any, error) {
	return struct {
		Path     string `json:"path"`
		Checksum string `json:"checksum"`
	}{
		Path:     d.Path,
		Checksum: d.Checksum,
	}, nil
}

// SecretValues reports the contents by checksum so that an audit records content changes without their values.
func (d DataFile) SecretValues() (map[string]any, error) {
	return map[string]any{"/data": d.Checksum}, nil
}

func (d DataFile) GetID() int64             { return d.ID }
func (d DataFile) GetName() string          { return d.Path }
func (d DataFile) GetType() meta.EntityType { return meta.EntityTypeDataFile }

func (d *DataFile) Validate() error {
	errs := meta.NewEntityValidationError("Data File")
	if err := d.validatePath(); err != nil {
		errs.AddError(err)
	}
	if err := d.validateContents(); err != nil {
		errs.AddError(err)
	}
	if err := d.CalculateChecksum(); err != nil {
		errs.AddError(err)
	}
	return errs.Err()
}

func (d *DataFile) validateContents() error {
	if d.ContentsValidator == nil {
		return nil
	}
	return d.ContentsValidator.ValidateCode()
}

func (d *DataFile) SetContentsValidator(validatorType ContentsValidatorType) error {
	switch validatorType {
	case ContentsValidatorNone, "":
		d.ContentsValidator = nil
	case ContentsValidatorJSValidate:
		v, err := filevalidation.NewFileValidator(
			filevalidation.ValidatorTypeJS,
			meta.Link{},
			d.Path,
			d.Data,
			filevalidation.ValidationContext{},
		)
		if err != nil {
			return err
		}
		d.ContentsValidator = v
	default:
		return meta.NewEntityValErrorField("Data File", "validate_contents", "unknown validator type")
	}
	return nil
}

func (d *DataFile) CalculateChecksum() error {
	if d.Data == nil {
		return errors.New("data is required")
	}
	checksum := md5.Sum(d.Data)
	d.Checksum = hex.EncodeToString(checksum[:])
	return nil
}

func (d *DataFile) GetChecksum() (string, error) {
	if d.Checksum == "" {
		if err := d.CalculateChecksum(); err != nil {
			return "", err
		}
	}
	return d.Checksum, nil
}

func (d *DataFile) WriteDown(dir string) error {
	filePath := filepath.Join(dir, d.Path)
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filePath, d.Data, 0o644)
}

func (d *DataFile) HasChanged(dir string) (bool, error) {
	filePath := filepath.Join(dir, d.Path)
	if !fileExists(filePath) {
		return true, nil
	}
	realMd5, err := md5File(filePath)
	if err != nil {
		return true, err
	}
	if checksum, err := d.GetChecksum(); err != nil {
		return true, err
	} else if checksum == realMd5 {
		return false, nil
	}
	return true, nil
}

func (d *DataFile) CalculateChecksumFrom(dir string) error {
	if err := d.validatePath(); err != nil {
		return err
	}
	filePath := filepath.Join(dir, d.Path)
	if !fileExists(filePath) {
		return errors.New("file does not exist")
	}
	checksum, err := md5File(filePath)
	if err != nil {
		return err
	}
	d.Checksum = checksum
	return nil
}

func (d *DataFile) ReadFrom(dir string) error {
	if err := d.validatePath(); err != nil {
		return err
	}
	filePath := filepath.Join(dir, d.Path)
	if !fileExists(filePath) {
		return errors.New("file does not exist")
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	d.Data = data
	if err := d.CalculateChecksum(); err != nil {
		return err
	}
	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func md5File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
