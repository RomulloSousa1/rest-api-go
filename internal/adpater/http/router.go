package http

import (
	"github.com/RomulloSousa1/rest-api-go/internal/adpater/http/handler"
	"github.com/RomulloSousa1/rest-api-go/internal/usecase"

	"github.com/gin-gonic/gin"
)

func SetupRouter(container *usecase.Container) *gin.Engine {
	r := gin.Default()

	userHandler := handler.NewUserHandle(container.User)

	api := r.Group("/api/v1")
	{
		api.GET("/ping", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{
				"message": "pong",
			})
		})
		users := api.Group("/users")
		{
			users.POST("/", userHandler.Create)
			users.GET("/", userHandler.GetAllUser)
			users.GET("/:id", userHandler.GetUserByID)
			users.PATCH("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}

	return r
}
