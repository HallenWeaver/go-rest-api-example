package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func TestIPLimiterBlocksTheRequestAfterTheBurst(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := NewIPLimiter(rate.Every(time.Hour), 1)
	router := gin.New()
	router.POST("/user", limiter.Handler(), func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	first := post(router, "/user")
	second := post(router, "/user")
	if first.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want 201", first.Code)
	}
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429", second.Code)
	}
}

func post(router *gin.Engine, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, target, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
