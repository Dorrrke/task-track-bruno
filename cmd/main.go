package main

import (
	"fmt"
	"rest/internal/api"
	"rest/internal/api/auth"
	"rest/internal/repository/memstorage"
	"time"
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
