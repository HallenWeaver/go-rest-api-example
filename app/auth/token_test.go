package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/gin-gonic/gin"
)

type stubActive struct {
	err error
}

func (s stubActive) ConfirmActive(context.Context, string) error {
	return s.err
}

func TestRoundTrip(t *testing.T) {
	svc := testService(t)
	token, err := svc.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	userID, err := svc.UserIDFromHeader("Bearer " + token)
	if err != nil {
		t.Fatal(err)
	}
	if userID != "user-1" {
		t.Fatalf("user id = %q", userID)
	}
}

func TestRejectsWrongSecretAndBadHeader(t *testing.T) {
	svc := testService(t)
	token, err := svc.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	other, err := NewService("another-secret-value")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Parse(token); err == nil {
		t.Fatal("expected reject for a token signed by a different secret")
	}
	if _, err := svc.UserIDFromHeader("Token " + token); err == nil {
		t.Fatal("expected reject for a non-bearer header")
	}
}

func TestRejectsShortSecret(t *testing.T) {
	if _, err := NewService("too-short"); err == nil {
		t.Fatal("expected reject for a short secret")
	}
}

func TestRequireUserRejectsInactiveAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := testService(t)
	token, err := svc.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/private", RequireUser(svc, stubActive{err: apperr.ErrInvalidCredentials}), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireUserAllowsActiveAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := testService(t)
	token, err := svc.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/private", RequireUser(svc, stubActive{}), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestRequireUserReportsLookupFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := testService(t)
	token, err := svc.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/private", RequireUser(svc, stubActive{err: errors.New("db down")}), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}

func testService(t *testing.T) *Service {
	t.Helper()
	svc, err := NewService("test-secret-please-change")
	if err != nil {
		t.Fatal(err)
	}
	return svc
}
