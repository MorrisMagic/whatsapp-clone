package main

import (
	"os"
	"whatsapp-backend/controllers"
	"whatsapp-backend/initializers"
	"whatsapp-backend/middleware"
	"whatsapp-backend/websocket"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.DotEnv()
	initializers.ConnectDB()
	initializers.SyncDB()
}

func main() {
	app := gin.Default()
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
	m := websocket.NewMelody()

	app.GET("/ws", websocket.WebsocketHandler(m))

	app.POST("/api/signup", controllers.Signup)
	app.POST("/api/login", controllers.Login)
	app.GET("/api/user", middleware.RequireAuth, controllers.User)
	app.GET("/api/logout", middleware.RequireAuth, controllers.Logout)
	app.GET("/api/contacts", middleware.RequireAuth, controllers.AllContancts)
	app.GET("/api/messages/:id", middleware.RequireAuth, controllers.GetMessages)

	app.Run(os.Getenv("PORT"))
}
