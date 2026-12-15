package middleware

import (
	"fmt"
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

func TestCleanupWaitsForTheInterval(t *testing.T) {
	limiter := NewIPLimiter(rate.Inf, 1)
	now := time.Now()
	limiter.lastCleanup = now
	for i := 0; i < 8; i++ {
		limiter.visitors[fmt.Sprint(i)] = &visitor{
			limiter: rate.NewLimiter(rate.Inf, 1),
			seen:    now.Add(-time.Hour),
		}
	}

	if !limiter.allow("fresh") {
		t.Fatal("expected the request to be allowed")
	}
	if len(limiter.visitors) != 9 {
		t.Fatalf("visitors = %d, want 9 while the cleanup interval has not elapsed", len(limiter.visitors))
	}

	limiter.lastCleanup = now.Add(-cleanupInterval)
	if !limiter.allow("fresh") {
		t.Fatal("expected the request to be allowed")
	}
	if _, ok := limiter.visitors["0"]; ok {
		t.Fatal("stale visitor remained after the cleanup interval")
	}
	if _, ok := limiter.visitors["fresh"]; !ok {
		t.Fatal("current visitor was removed")
	}
}

func post(router *gin.Engine, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, target, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
