package memstorage

import (
	"time"
	"uuid"

	domainerrors "github.com/Dorrrke/task-track-bruno/internal/domain/errors"
	"github.com/Dorrrke/task-track-bruno/internal/domain/models"
)

func (s *Storage) NewTask(task models.Task) error {
	for _, t := range s.tasks {
		if t.Title == task.Title {
			return domainerrors.ErrTaskAlredyExists
		}
	}
	s.tasks = append(s.tasks, task)
	return nil
}

func (s *Storage) GetAll(uid uuid.UUID) []models.Task {
	var tasks []models.Task
	for _, task := range s.tasks {
		if task.OwnerID == uid {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

func (s *Storage) GetByID(uid, id uuid.UUID) (models.Task, error) {
	for _, t := range s.tasks {
		if t.ID == id && t.OwnerID == uid {
			return t, nil
		}
	}

	return models.Task{}, domainerrors.ErrTaskNotFoundByID
}

func (s *Storage) UpdateTask(task models.Task) (models.Task, error) {
	for index, t := range s.tasks {
		if t.ID == task.ID && t.OwnerID == task.OwnerID {
			s.tasks[index].Title = task.Title
			s.tasks[index].OwnerID = task.OwnerID
			s.tasks[index].UpdatedAt = time.Now()
			return s.tasks[index], nil
		}
	}

	return models.Task{}, domainerrors.ErrTaskNotFoundByID
}
