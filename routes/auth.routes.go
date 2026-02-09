package routes

import (
	"myModule/controllers"
	// "myModule/middleware"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(route *gin.Engine) {
	route.POST("/login", controllers.Login)
	route.POST("/forgot-password", controllers.ForgotPassword)
	route.POST("/verify-otp", controllers.VerifyOTP)
	route.POST("/reset-password", controllers.ResetPassword)
}
