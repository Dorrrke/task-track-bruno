package api

import (
	"errors"
	"fmt"
	"net/http"
	"time"
	"uuid"

	domainerrors "github.com/Dorrrke/task-track-bruno/internal/domain/errors"
	"github.com/Dorrrke/task-track-bruno/internal/domain/models"

	"github.com/gin-gonic/gin"
)

func (api *TaskAPI) NewTaskHandler(ctx *gin.Context) {
	userID := ctx.GetString("userID")
	uid, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	var task models.Task

	err = ctx.ShouldBindBodyWithJSON(&task)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, fmt.Errorf("Внутренняя ошибка сервера"))
		return
	}

	task.ID = uuid.New()
	task.CreateadAt = time.Now()
	task.UpdatedAt = time.Now()
	task.OwnerID = uid

	api.repo.PrintStorage()

	err = api.repo.NewTask(task)
	if err != nil {
		if errors.Is(err, domainerrors.ErrTaskAlredyExists) {
			ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fmt.Println("Задача сохранена")
	api.repo.PrintStorage()
	ctx.JSON(http.StatusCreated, gin.H{"status": "Задача создана", "task_id": task.ID})
}

func (api *TaskAPI) GetAllHandler(ctx *gin.Context) {
	userID := ctx.GetString("userID")
	uid, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	ctx.JSON(200, api.repo.GetAll(uid))
}

func (api *TaskAPI) GetTaskByIDHandler(ctx *gin.Context) {
	userID := ctx.GetString("userID")
	uid, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	id := ctx.Param("id")

	taskUID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "неверный id задачи"})
		return
	}

	task, err := api.repo.GetByID(uid, taskUID)
	if err != nil {
		if errors.Is(err, domainerrors.ErrTaskNotFoundByID) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusFound, task)
}

func (api *TaskAPI) UpdateTaskByIDHandler(ctx *gin.Context) {
	userID := ctx.GetString("userID")
	uid, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}
	var task models.Task

	err = ctx.ShouldBindBodyWithJSON(&task)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task.OwnerID = uid

	updatedTask, err := api.repo.UpdateTask(task)
	if err != nil {
		if errors.Is(err, domainerrors.ErrTaskNotFoundByID) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, updatedTask)
}
