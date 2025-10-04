package storage

import (
	"fmt"

	"github.com/Maratik05/storage/internal/file"
	"github.com/google/uuid"
)

type Storage struct {
	Files map[uuid.UUID]*file.File
}

func NewStorage() *Storage {
	return &Storage{
		Files: make(map[uuid.UUID]*file.File),
	}
}

func (s *Storage) Upload(filename string, text []byte) (*file.File, error) {
	file, err := file.NewFile(filename, text)
	if err != nil {
		return nil, err
	}
	s.Files[file.ID] = file
	return file, nil
}

func (s *Storage) GetByID(fileID uuid.UUID) (*file.File, error) {
	foundFile, ok := s.Files[fileID]
	if !ok {
		return nil, fmt.Errorf("file %v not found", foundFile.ID)
	}
	return foundFile, nil
}
