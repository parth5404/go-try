package handlers

import (
	"context"
	"crud-auth-go/internal/models"
	"crud-auth-go/internal/service"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authsvc *service.Auth
}

func NewAuthHandler(svc *service.Auth) *AuthHandler {
	return &AuthHandler{
		authsvc: svc,
	}
}

func (ah *AuthHandler) Login(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second) // 5 seconds is safer than 5 milliseconds
	defer cancel()
	var req models.LoginRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "invalid body",
		})
		return
	}
	token, err := ah.authsvc.LoginJWT(ctx, req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Token Creation Error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}

func (ah *AuthHandler) SignUp(c *gin.Context) {
	// Idiomatic Go: derive the context from the incoming HTTP request.
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second) // 5 seconds is safer than 5 milliseconds
	defer cancel()

	var req models.User
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "invalid body",
		})
		return
	}

	err = ah.authsvc.SignUp(ctx, req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "User Saved",
	})

}
