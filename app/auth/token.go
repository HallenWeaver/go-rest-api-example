// Package auth issues and checks bearer JWTs and exposes the signed-in user to handlers.
package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// ActiveChecker confirms the user id in a token still maps to an active account.
type ActiveChecker interface {
	ConfirmActive(ctx context.Context, userID string) error
}

const (
	minSecretLength = 16
	tokenTTL        = time.Hour
	issuer          = "go-rest-api-example"
	userIDKey       = "authUserID"
)

// Service signs and validates JWTs with a shared HMAC secret.
type Service struct {
	secret []byte
}

// NewService rejects empty or very short secrets so a missing env var cannot sign tokens.
func NewService(secret string) (*Service, error) {
	if len(secret) < minSecretLength {
		return nil, fmt.Errorf("JWT secret must be at least %d characters", minSecretLength)
	}
	return &Service{secret: []byte(secret)}, nil
}

// Generate returns a signed bearer token for userID.
func (s *Service) Generate(userID string) (string, error) {
	if userID == "" {
		return "", errors.New("user id is required")
	}
	now := time.Now()
	claims := model.JWTTokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// Parse validates a signed token and returns the user id.
func (s *Service) Parse(signed string) (string, error) {
	token, err := jwt.ParseWithClaims(signed, &model.JWTTokenClaims{}, func(token *jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(*model.JWTTokenClaims)
	if !ok || !token.Valid || claims.UserID == "" {
		return "", errors.New("invalid token")
	}
	return claims.UserID, nil
}

// UserIDFromHeader reads an Authorization header of the form "Bearer <token>".
func (s *Service) UserIDFromHeader(header string) (string, error) {
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", errors.New("invalid authorization header")
	}
	return s.Parse(strings.TrimSpace(header[len(prefix):]))
}

// RequireUser rejects requests that do not carry a valid bearer token for an active user.
func RequireUser(tokens *Service, users ActiveChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := tokens.UserIDFromHeader(c.GetHeader("Authorization"))
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}
		if err := users.ConfirmActive(c.Request.Context(), userID); err != nil {
			if errors.Is(err, apperr.ErrInvalidCredentials) {
				c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
				return
			}
			slog.Error("active user check failed", "error", err, "path", c.Request.URL.Path)
			c.AbortWithStatusJSON(500, gin.H{"error": "internal server error"})
			return
		}
		c.Set(userIDKey, userID)
		c.Next()
	}
}

// CurrentUserID returns the user id stored by RequireUser.
func CurrentUserID(c *gin.Context) (string, bool) {
	value, ok := c.Get(userIDKey)
	if !ok {
		return "", false
	}
	userID, ok := value.(string)
	if !ok || userID == "" {
		return "", false
	}
	return userID, true
}
