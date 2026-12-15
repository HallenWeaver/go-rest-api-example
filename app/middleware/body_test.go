package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLimitBodyRejectsADeclaredOversizedLength(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(LimitBody(32))
	router.POST("/user", func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	req := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(`{"ok":true}`))
	req.ContentLength = 64
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
}

func TestLimitBodyRejectsChunkedTrailingBytes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var bound bool
	router := gin.New()
	router.Use(LimitBody(32))
	router.POST("/user", func(c *gin.Context) {
		var payload map[string]any
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		bound = true
		c.Status(http.StatusCreated)
	})

	body := `{"ok":true}` + strings.Repeat(" ", 64)
	req := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(body))
	req.ContentLength = -1
	req.Body = io.NopCloser(strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
	if bound {
		t.Fatal("handler accepted a body past the limit")
	}
}

func TestLimitBodyAllowsASmallChunkedBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(LimitBody(32))
	router.POST("/user", func(c *gin.Context) {
		var payload map[string]any
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusCreated)
	})

	body := `{"ok":true}`
	req := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(body))
	req.ContentLength = -1
	req.Body = io.NopCloser(strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
}
