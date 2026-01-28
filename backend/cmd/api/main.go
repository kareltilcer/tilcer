package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/tilcer/backend/internal/auth"
	"github.com/tilcer/backend/internal/db"
	"github.com/tilcer/backend/internal/todo"
)

func main() {
	_ = godotenv.Load()

	db.InitDB()

	r := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowCredentials = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	r.POST("/register", auth.Register)
	r.POST("/login", auth.Login)
	r.POST("/logout", auth.Logout)

	r.GET("/todos/public", todo.GetPublicTodos)

	authorized := r.Group("/")
	authorized.Use(auth.AuthMiddleware())
	{
		authorized.POST("/todos", todo.CreateTodo)
		authorized.GET("/todos", todo.GetUserTodos)
		authorized.PUT("/todos/:id", todo.UpdateTodo)
		authorized.DELETE("/todos/:id", todo.DeleteTodo)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	r.Run(":" + port)
}
