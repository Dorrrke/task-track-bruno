package domainerrors

import "errors"

// Users
var (
	ErrUserNotFound     = errors.New("Пользователь с таким email не найден")
	ErrInvalidCreds     = errors.New("Неверный пароль")
	ErrUserAlredyExists = errors.New("Пользователь с таким email уже зарегестрирован")
)

// Tasks
var (
	ErrTaskNotFoundByID = errors.New("Задача с таким ID не найдена")
	ErrTaskAlredyExists = errors.New("Задача с таким именем уже существует")
)
