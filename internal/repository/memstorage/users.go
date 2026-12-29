package memstorage

import (
	domainerrors "rest/internal/domain/errors"
	"rest/internal/domain/models"
	"time"
	"uuid"
)

func (s *Storage) CreateUser(user models.CreateUserRequest) (uuid.UUID, error) {
	for _, u := range s.users {
		if u.Email == user.Email {
			return uuid.Nil(), domainerrors.ErrUserAlredyExists
		}
	}

	dbUser := models.User{
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.Password,
		ID:        uuid.New(),
		CreatedAt: time.Now(),
	}

	s.users = append(s.users, dbUser)

	return dbUser.ID, nil
}

func (s *Storage) GetUserByEmail(email string) (models.User, error) {
	for _, u := range s.users {
		if u.Email == email {
			return u, nil
		}
	}

	return models.User{}, domainerrors.ErrUserNotFound
}
