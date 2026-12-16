package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type adminService struct {
	MockUserService
	role     model.UserRole
	accounts []model.Account
	setErr   error
	setCalls int
	lastID   string
	lastFlag bool
}

func (s *adminService) ConfirmActive(context.Context, string) (model.UserRole, error) {
	return s.role, nil
}

func (s *adminService) ListAccounts(context.Context) ([]model.Account, error) {
	return s.accounts, nil
}

func (s *adminService) SetActive(_ context.Context, _, targetID string, active bool) (model.Account, error) {
	s.setCalls++
	s.lastID = targetID
	s.lastFlag = active
	if s.setErr != nil {
		return model.Account{}, s.setErr
	}
	return model.Account{ID: bson.ObjectID{}, Username: "ada", IsActive: active}, nil
}

func adminRequest(method, target, token, body string) *http.Request {
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func TestAdminListRejectsAStandardUser(t *testing.T) {
	svc := &adminService{role: model.Standard}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.GET("/admin/user", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.ListAccounts)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodGet, "/admin/user", token, ""))
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.JSONEq(t, `{"error":"forbidden"}`, rec.Body.String())
}

func TestAdminListOmitsPassword(t *testing.T) {
	svc := &adminService{
		role: model.Admin,
		accounts: []model.Account{{
			Username: "ada",
			Email:    "ada@example.com",
			Role:     model.Standard,
			IsActive: true,
		}},
	}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.GET("/admin/user", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.ListAccounts)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodGet, "/admin/user", token, ""))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "password")
	assert.Contains(t, rec.Body.String(), `"users"`)
}

func TestAdminPatchRejectsSelfTarget(t *testing.T) {
	actorID := bson.NewObjectID().Hex()
	svc := &adminService{role: model.Admin, setErr: apperr.ErrForbidden}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(actorID)
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+actorID, token, `{"isactive":false}`))
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.JSONEq(t, `{"error":"cannot change your own account"}`, rec.Body.String())
}

func TestAdminPatchUpdatesAnotherUser(t *testing.T) {
	targetID := bson.NewObjectID().Hex()
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+targetID, token, `{"isactive":false}`))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, 1, svc.setCalls)
	assert.Equal(t, targetID, svc.lastID)
	assert.False(t, svc.lastFlag)

	var account model.Account
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &account))
	assert.False(t, account.IsActive)
	assert.NotContains(t, rec.Body.String(), "password")
}

func TestAdminPatchReturnsNotFound(t *testing.T) {
	svc := &adminService{role: model.Admin, setErr: apperr.ErrNotFound}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, `{"isactive":true}`))
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAdminListReturnsAnEmptyCollection(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.GET("/admin/user", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.ListAccounts)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodGet, "/admin/user", token, ""))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"users":[]}`, rec.Body.String())
}

func TestAdminPatchRejectsANullFlag(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, `{"isactive":null}`))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Zero(t, svc.setCalls)
}

func TestAdminPatchRejectsAMissingFlag(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, `{}`))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Zero(t, svc.setCalls)
}

func TestAdminPatchRejectsAnUnknownField(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, `{"isactive":false,"role":"Admin"}`))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Zero(t, svc.setCalls)
}

func TestAdminPatchRejectsTrailingJSON(t *testing.T) {
	svc := &adminService{role: model.Admin}
	router := gin.New()
	handler := NewAdminHandler(svc)
	router.PATCH("/admin/user/:id", auth.RequireUser(testTokens, svc), auth.RequireAdmin(), handler.SetActive)

	token, err := testTokens.Generate(bson.NewObjectID().Hex())
	require.NoError(t, err)
	for _, body := range []string{
		`{"isactive":false}{"role":"Admin"}`,
		`{"isactive":false} trailing`,
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, adminRequest(http.MethodPatch, "/admin/user/"+bson.NewObjectID().Hex(), token, body))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	}
	assert.Zero(t, svc.setCalls)
}
