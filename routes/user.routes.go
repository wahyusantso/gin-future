package routes

import (
	"gin-future/handlers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine) {
	users := r.Group("/users")
	{
		users.GET("/checking-name", handlers.HandleName)
		users.GET("/address/:id", handlers.AddressById)
		users.POST("/create", handlers.HandleBody)
	}
}
