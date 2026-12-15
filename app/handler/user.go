package handler

import (
	"net/http"

	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserService service.IUserService
}

func NewUserHandler(userService service.IUserService) *UserHandler {
	return &UserHandler{UserService: userService}
}

func (h *UserHandler) CreateStandardUser(c *gin.Context) {
	var newUser model.User
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	storedUser, err := h.UserService.CreateUser(c.Request.Context(), newUser, model.Standard)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	storedUser.Password = ""
	c.JSON(http.StatusCreated, storedUser)
}
