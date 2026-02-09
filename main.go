package main

import (
	"fmt"
	"myModule/config"
	"myModule/routes"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"

)

func main() {
	r:= gin.Default()
	fmt.Println("Starting server...")
	config.ConnectDB()

	
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))


	routes.UserRoutes(r)
	routes.AuthRoutes(r)
	r.Run(":8081")
}