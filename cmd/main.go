package main

import (
	"fmt"
	"time"

	"github.com/Dorrrke/task-track-bruno/internal/api"
	"github.com/Dorrrke/task-track-bruno/internal/api/auth"
	"github.com/Dorrrke/task-track-bruno/internal/repository/memstorage"
)

func main() {
	fmt.Println("Start Task Trak API")

	tm := auth.NewTokenManager(
		[]byte("super_secret"),
		"TaskTrekerAPI",
		15*time.Minute,
		30*24*time.Hour,
	)

	storage := memstorage.New()

	server := api.NewTaskAPI(storage, tm)

	server.Start()
}
