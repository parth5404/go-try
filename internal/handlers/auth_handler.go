package handlers

import (
	"crud-auth-go/internal/models"
	"crud-auth-go/internal/service"
	"net/http"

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
	var req models.LoginRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "invalid body",
		})
		return
	}
	token, err := ah.authsvc.LoginJWT(req)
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
	var req models.User
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "invalid body",
		})
		return
	}
	err = ah.authsvc.SignUp(req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "DB Problem",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "User Saved",
	})

}
