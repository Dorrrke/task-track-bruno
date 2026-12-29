package memstorage

import (
	"fmt"

	"github.com/Dorrrke/task-track-bruno/internal/domain/models"
)

type Storage struct {
	tasks []models.Task
	users []models.User
}

func New() *Storage {
	return &Storage{
		tasks: []models.Task{},
		users: []models.User{},
	}
}

func (s *Storage) PrintStorage() {
	if s.tasks == nil {
		fmt.Println("Пусто")
	}
	fmt.Println("Кол-во задач:", len(s.tasks))
}
