package router

import (
	"github.com/gin-gonic/gin"
	"your-service/internal/handlers"
	"your-service/internal/service"
	"your-service/internal/repository"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	repo := repository.NewUserRepository()
	svc := service.NewUserService(repo)
	handler := handlers.NewUserHandler(svc)

	api := r.Group("/api/v1")
	api.GET("/users", handler.GetUsers)

	return r
}
