package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type FileSystemStorage struct {
	root string
}

func NewFileSystemStorage(root string) (*FileSystemStorage, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	return &FileSystemStorage{root: root}, nil
}

func (fs *FileSystemStorage) Put(key string, data io.Reader) (FileInfo, error) {
	path := filepath.Join(fs.root, key)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return FileInfo{}, err
	}
	file, err := os.Create(path)
	if err != nil {
		return FileInfo{}, err
	}

	size, err := io.Copy(file, data)
	if err = errors.Join(err, file.Close()); err != nil {
		return FileInfo{}, err
	}

	return FileInfo{Key: key, Size: size}, nil
}

func (fs *FileSystemStorage) List(prefix string) ([]FileInfo, error) {
	dir := filepath.Join(fs.root, prefix)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []FileInfo{}, nil
		}
		return nil, err
	}

	var objects []FileInfo
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			return nil, infoErr
		}
		objects = append(objects, FileInfo{
			Key:  filepath.Join(prefix, entry.Name()),
			Size: info.Size(),
		})
	}
	return objects, nil
}

func (fs *FileSystemStorage) Delete(_ context.Context, key string) error {
	return os.Remove(filepath.Join(fs.root, key))
}

func (fs *FileSystemStorage) Close() error {
	return nil
}
