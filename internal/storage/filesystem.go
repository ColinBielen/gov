package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type FileSystemStorage struct {
	BaseDir string
}

func NewFileSystemStorage(base string) *FileSystemStorage {
	os.MkdirAll(filepath.Join(base, "input"), 0755)
	os.MkdirAll(filepath.Join(base, "output"), 0755)
	os.MkdirAll(filepath.Join(base, "thumbs"), 0755)
	return &FileSystemStorage{BaseDir: base}
}

func (fs *FileSystemStorage) SaveInput(file io.Reader, filename string) (string, error) {
	path := filepath.Join(fs.BaseDir, "input", filename)
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer out.Close()
	_, err = io.Copy(out, file)
	return path, err
}

func (fs *FileSystemStorage) OutputPath(id string) string {
	return filepath.Join(fs.BaseDir, "output", fmt.Sprintf("%s.mp4", id))
}

func (fs *FileSystemStorage) ThumbPath(id string) string {
	return filepath.Join(fs.BaseDir, "thumbs", fmt.Sprintf("%s.jpg", id))
}
