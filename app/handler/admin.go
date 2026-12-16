package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/service"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	UserService service.IUserService
}

func NewAdminHandler(userService service.IUserService) *AdminHandler {
	return &AdminHandler{UserService: userService}
}

func (h *AdminHandler) ListAccounts(c *gin.Context) {
	accounts, err := h.UserService.ListAccounts(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if accounts == nil {
		accounts = []model.Account{}
	}
	c.JSON(http.StatusOK, model.AccountList{Users: accounts})
}

func (h *AdminHandler) SetActive(c *gin.Context) {
	active, ok := bindActiveFlag(c)
	if !ok {
		return
	}
	actorID, ok := auth.CurrentUserID(c)
	if !ok {
		writeUnauthorized(c)
		return
	}
	account, err := h.UserService.SetActive(c.Request.Context(), actorID, c.Param("id"), active)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, account)
}

func bindActiveFlag(c *gin.Context) (bool, bool) {
	var body struct {
		IsActive *bool `json:"isactive"`
	}
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil || body.IsActive == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "isactive is required"})
		return false, false
	}
	var trailing struct{}
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "isactive is required"})
		return false, false
	}
	return *body.IsActive, true
}
