package dataservice

import (
	"path/filepath"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
)

func filemap(files []datasource.DataFile, dir string) map[string]datasource.DataFile {
	filemap := make(map[string]datasource.DataFile, len(files))
	for _, file := range files {
		filePath := filepath.Join(dir, file.Path)
		filemap[filePath] = file
	}
	return filemap
}
