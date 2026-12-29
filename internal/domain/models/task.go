package models

import (
	"time"
	"uuid"
)

type Task struct {
	ID         uuid.UUID `json:"task_id"`
	Title      string    `json:"title"`
	Desc       string    `json:"desc"`
	OwnerID    uuid.UUID `json:"owner_id"`
	CreateadAt time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateTaskRequest struct {
	Title string `json:"title" binding:"required"`
	Desc  string `json:"desc"`
}
