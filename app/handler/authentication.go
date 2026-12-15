package handler

import (
	"net/http"

	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/service"
	"github.com/gin-gonic/gin"
)

type AuthenticationHandler struct {
	UserService service.IUserService
	Tokens      *auth.Service
}

func NewAuthenticationHandler(userService service.IUserService, tokens *auth.Service) *AuthenticationHandler {
	return &AuthenticationHandler{
		UserService: userService,
		Tokens:      tokens,
	}
}

func (h *AuthenticationHandler) LoginUser(c *gin.Context) {
	var loginUser model.TokenRequest
	if err := c.ShouldBindJSON(&loginUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid login payload"})
		return
	}

	user, err := h.UserService.LoginUser(c.Request.Context(), loginUser)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	tokenString, err := h.Tokens.Generate(user.ID.Hex())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}
