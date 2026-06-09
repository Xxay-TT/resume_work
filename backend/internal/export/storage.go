package export

import (
	"os"
	"path/filepath"
)

type Storage interface {
	Save(fileName string, data []byte) (string, error)
	Read(path string) ([]byte, error)
}

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) *LocalStorage {
	if baseDir == "" {
		baseDir = "storage/exports"
	}
	return &LocalStorage{baseDir: baseDir}
}

func (s *LocalStorage) Save(fileName string, data []byte) (string, error) {
	if err := os.MkdirAll(s.baseDir, 0755); err != nil {
		return "", err
	}
	path := filepath.Join(s.baseDir, filepath.Base(fileName))
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return path, nil
}

func (s *LocalStorage) Read(path string) ([]byte, error) {
	return os.ReadFile(path)
}
