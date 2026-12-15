package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter *rate.Limiter
	seen    time.Time
}

const (
	visitorTTL      = 3 * time.Minute
	cleanupInterval = time.Minute
)

// IPLimiter allows a fixed rate of requests per client IP.
type IPLimiter struct {
	mu          sync.Mutex
	visitors    map[string]*visitor
	limit       rate.Limit
	burst       int
	lastCleanup time.Time
}

// NewIPLimiter builds a limiter. limit is the sustained rate and burst is how
// many requests can arrive at once before the rate applies.
func NewIPLimiter(limit rate.Limit, burst int) *IPLimiter {
	return &IPLimiter{
		visitors: map[string]*visitor{},
		limit:    limit,
		burst:    burst,
	}
}

// PublicPostLimiter is the budget for registration and login.
// Five requests may arrive together, then ten per minute.
func PublicPostLimiter() *IPLimiter {
	return NewIPLimiter(rate.Every(6*time.Second), 5)
}

// Handler rejects the request with 429 once the caller is over budget.
func (l *IPLimiter) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.allow(c.ClientIP()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			return
		}
		c.Next()
	}
}

func (l *IPLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.pruneLocked(now)
	v, ok := l.visitors[ip]
	if !ok {
		v = &visitor{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.visitors[ip] = v
	}
	v.seen = now
	return v.limiter.Allow()
}

func (l *IPLimiter) pruneLocked(now time.Time) {
	if now.Sub(l.lastCleanup) < cleanupInterval {
		return
	}
	l.lastCleanup = now
	cutoff := now.Add(-visitorTTL)
	for ip, v := range l.visitors {
		if v.seen.Before(cutoff) {
			delete(l.visitors, ip)
		}
	}
}
