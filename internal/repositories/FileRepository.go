package repositories

import (
	"io"
	"os"
	"sync"
)

type FileRepository struct {

}


func NewFileRepository() *FileRepository {
	return &FileRepository{
		
	}
}

var (
	singleton     TextRepository
	singletonOnce sync.Once
)

func GetFileRepository() TextRepository {
	singletonOnce.Do(func() {
		singleton = NewFileRepository()
	})
	return singleton
}

func (r *FileRepository) ReadAll(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func (r *FileRepository) WriteAll(path string, text string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.WriteString(file, text)
	if err != nil {
		return err
	}

	return nil
}