package api

import (
	"errors"
	"net/http"
	"uuid"

	domainerrors "github.com/Dorrrke/task-track-bruno/internal/domain/errors"
	"github.com/Dorrrke/task-track-bruno/internal/domain/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func (api *TaskAPI) LoginHandler(ctx *gin.Context) {
	var us models.LoginUserRequest
	err := ctx.ShouldBindBodyWithJSON(&us)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dbUser, err := api.repo.GetUserByEmail(us.Email)
	if err != nil {
		if errors.Is(err, domainerrors.ErrUserNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(us.Password))
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": domainerrors.ErrInvalidCreds.Error()})
		return
	}

	access, err := api.tokenMng.IssueAccess(dbUser.ID, uuid.New().String())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	refresh, err := api.tokenMng.IssueRefresh(dbUser.ID, uuid.New().String())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		Path:     "/api/refresh",
		HttpOnly: true,
		Secure:   false,
		MaxAge:   int(api.tokenMng.RefreshTTL),
	})

	ctx.JSON(http.StatusOK, gin.H{
		"user_id":      dbUser.ID.String(),
		"token_type":   "Bearer",
		"access_token": access,
	})
}

func (api *TaskAPI) RegisterHandler(ctx *gin.Context) {
	var us models.CreateUserRequest
	err := ctx.ShouldBindBodyWithJSON(&us)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(us.Password), bcrypt.DefaultCost)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	us.Password = string(hash)

	uid, err := api.repo.CreateUser(us)
	if err != nil {
		if errors.Is(err, domainerrors.ErrUserAlredyExists) {
			ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"user_id": uid.String()})
}
