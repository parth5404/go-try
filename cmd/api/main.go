package main

import (
	"context"
	"crud-auth-go/internal/config"
	"crud-auth-go/internal/handlers"
	"crud-auth-go/internal/models"
	"crud-auth-go/internal/repository"
	"crud-auth-go/internal/service"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func test() gin.HandlerFunc {

	return func(c *gin.Context) {
		var req models.Payload
		err := c.ShouldBindJSON(&req)
		if err != nil {
			c.JSON(400, gin.H{
				"error": "invalid body",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
		bMap, bok := req.Before.(map[string]interface{})
		if !bok {
			log.Println("Cannot convert beforeMap")
		}
		fmt.Println((bMap["eds"]) == true)
		// aMap, aok := req.After.(map[string]interface{})
		// if !aok {
		// 	log.Println("Cannot convert afterMap")
		// }
		//fmt.Println(aMap)

	}
}
func main() {
	r := gin.Default()
	err := godotenv.Load()
	bgctx := context.Background()
	if err != nil {
		log.Fatal("Error loading .env file")
		return
	}

	dbPool, err := config.ConnectDb(bgctx)
	if err != nil {
		log.Fatal("Cannot connect to database pool")
		return
	}
	defer dbPool.Close()
	redisClient, err := config.ConnectRedis(bgctx)
	if err != nil {
		log.Fatal("Cannot connect to redis")
		return
	}
	defer redisClient.Close()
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
