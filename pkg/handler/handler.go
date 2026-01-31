package handler

import (
	gin "github.com/gin-gonic/gin"
	"github.com/troxanna/todo-rest-server/pkg/service"
)

type Handler struct {
	service *service.Service
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	auth := router.Group("/api/auth") 
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
	}

	api := router.Group("/api") 
	{
			api.POST("/lists", h.createList)
			api.GET("/lists", h.getLists)
			api.GET("/lists/:listId", h.getListById)
			api.PUT("/lists/:listId", h.updateList)
			api.DELETE("/lists/:listId", h.deleteList)

			tasks := api.Group(":listId/tasks")
			{
				tasks.POST("/", h.createTask)
				tasks.GET("/", h.getTasks)
				tasks.GET("/:taskId", h.getTaskById)
				tasks.PUT("/:taskId", h.updateTask)
				tasks.DELETE("/:taskId", h.deleteTask)
			}
	}
	return router
}