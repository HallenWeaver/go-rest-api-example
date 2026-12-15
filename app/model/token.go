package model

import "github.com/golang-jwt/jwt/v5"

type TokenRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type JWTTokenClaims struct {
	UserID string `json:"userid"`
	jwt.RegisteredClaims
}
