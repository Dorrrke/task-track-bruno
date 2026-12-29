package api

import (
	"net/http"

	"github.com/Dorrrke/task-track-bruno/internal/api/auth"
	"github.com/Dorrrke/task-track-bruno/internal/repository/memstorage"

	"github.com/gin-gonic/gin"
)

type TaskAPI struct {
	srv      *http.Server
	repo     *memstorage.Storage
	tokenMng *auth.TokenManager
}

func NewTaskAPI(
	storage *memstorage.Storage,
	tm *auth.TokenManager,
) *TaskAPI {
	srv := http.Server{
		Addr: ":8080",
	}

	api := TaskAPI{
		srv:      &srv,
		repo:     storage,
		tokenMng: tm,
	}

	router := api.configureRouter()

	api.srv.Handler = router

	return &api
}

func (api *TaskAPI) Start() error {
	return api.srv.ListenAndServe()
}

func (api *TaskAPI) configureRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/hello", func(ctx *gin.Context) { ctx.String(200, "Hello") })

	router.POST("/login", api.LoginHandler) // http://localhost:8080/login
	router.POST("/register", api.RegisterHandler)

	tasks := router.Group("/tasks", auth.AuthMiddleware(api.tokenMng))
	{
		tasks.POST("/new", api.NewTaskHandler)
		tasks.GET("/all", api.GetAllHandler)
		tasks.GET("/:id", api.GetTaskByIDHandler)
		tasks.PUT("/", api.UpdateTaskByIDHandler)
	}

	user := router.Group("/user", auth.AuthMiddleware(api.tokenMng))
	{
		user.GET("/profile")
		user.PUT("/profile")
	}

	return router
}
