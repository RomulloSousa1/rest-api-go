package http

import (
	"rest-api-go/internal/adpater/http/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(userHandle *handler.UserHandle) *gin.Engine {
	r := gin.Default()



	api := r.Group("/api/v1")
	{
		api.GET("/ping", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{
				"message": "pong",
			})
		})
		users := api.Group("/users")
		{
			users.POST("/", userHandle.Create)
		}

	}

	return r
}
