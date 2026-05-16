package main

import (
	"crud-auth-go/internal/config"
	"crud-auth-go/internal/handlers"
	"crud-auth-go/internal/repository"
	"crud-auth-go/internal/service"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func test() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	}
}
func main() {
	r := gin.Default()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
		return
	}
	dbPool, err := config.ConnectDb()
	userRepo := repository.NewUserRepo(dbPool)
	authService := service.NewAuthService(userRepo)
	authHandler := handlers.NewAuthHandler(authService)

	r.GET("/ping", test())
	r.POST("/login", authHandler.Login)
	r.POST("/signup", authHandler.SignUp)

	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
