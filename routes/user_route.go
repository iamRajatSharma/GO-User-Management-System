package routes

import (
	"github.com/gin-gonic/gin"
	handler "github.com/iamrajatsharma/user-crud-app/handlers"
)

func UserRoutes(route *gin.Engine, handler *handler.UserHandler) {
	userGroup := route.Group("/user")
	{
		userGroup.GET("/", handler.GetAllUsers)
		userGroup.GET("/:id", handler.GetUserById)
		userGroup.PATCH("/:id", handler.UpdateUser)
		userGroup.DELETE("/:id", handler.DeleteUser)
		userGroup.POST("/", handler.AddUser)
	}
}
