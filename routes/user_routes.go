package routes

import (
	"myModule/controllers"
	"myModule/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(route *gin.Engine) {

	// protected := route.Group("/users")
	route.POST("/users", controllers.CreateUser)

	// protected.Use(middleware.AuthMiddleware())
	// {
		route.GET("/users", middleware.AuthMiddleware(), controllers.GetUsers)
		route.GET("/users/:id",middleware.AuthMiddleware(), controllers.GetUserByID)
		route.PUT("/users/:id", middleware.AuthMiddleware(),controllers.UpdateUser)
		route.DELETE("/users/:id", controllers.DeleteuUser)
	// }
}
