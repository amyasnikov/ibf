package datasource

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type DataFile struct {
	ID       int64
	Path     string
	Data     []byte
	Checksum string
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

func (d DataFile) GetID() int64             { return d.ID }
func (d DataFile) GetName() string          { return d.Path }
func (d DataFile) GetType() meta.EntityType { return meta.EntityTypeDataFile }

func (d *DataFile) Validate() error {
	errs := meta.NewEntityValidationError("Data File")
	if err := d.validatePath(); err != nil {
		errs := meta.NewEntityValidationError("Data File")
		errs.AddError(err)
		return errs.Err()
	}
	if err := d.CalculateChecksum(); err != nil {
		errs.AddError(err)
	}
	return errs.Err()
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
