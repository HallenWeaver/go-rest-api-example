package routes

import (
	"context"
	"time"

	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/config"
	"github.com/HallenWeaver/go-rest-api-example/app/handler"
	"github.com/HallenWeaver/go-rest-api-example/app/middleware"
	"github.com/HallenWeaver/go-rest-api-example/app/repository"
	"github.com/HallenWeaver/go-rest-api-example/app/service"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func InitializeRoutes(router *gin.Engine, mongoClient *mongo.Client, tokens *auth.Service, admin config.AdminAccount) error {
	userRepository, err := repository.NewUserRepository(mongoClient)
	if err != nil {
		return err
	}
	userService := service.NewUserService(userRepository)

	if admin.Username != "" {
		adminCtx, cancelAdmin := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelAdmin()
		if err := userService.EnsureAdmin(adminCtx, admin.Username, admin.Password, admin.Email); err != nil {
			return err
		}
	}

	characterRepository := repository.NewCharacterRepository(mongoClient)
	backfillCtx, cancelBackfill := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelBackfill()
	if err := characterRepository.EnsureIndexes(backfillCtx); err != nil {
		return err
	}
	if err := characterRepository.BackfillMissingAges(backfillCtx); err != nil {
		return err
	}
	characterService := service.NewCharacterService(characterRepository)
	characterHandler := handler.NewCharacterHandler(characterService)
	initializeCharacterRoutes(router, characterHandler, tokens, userService)

	publicPosts := middleware.PublicPostLimiter()
	userHandler := handler.NewUserHandler(userService)
	initializeUserRoutes(router, userHandler, publicPosts)

	adminHandler := handler.NewAdminHandler(userService)
	initializeAdminRoutes(router, adminHandler, tokens, userService)

	authenticationHandler := handler.NewAuthenticationHandler(userService, tokens)
	initializeAuthenticationRoutes(router, authenticationHandler, publicPosts)

	healthHandler := handler.NewHealthHandler(mongoClient)
	initializeHealthRoutes(router, healthHandler)
	return nil
}

func initializeCharacterRoutes(router *gin.Engine, characterHandler *handler.CharacterHandler, tokens *auth.Service, users auth.ActiveChecker) {
	character := router.Group("/character", auth.RequireUser(tokens, users))
	character.GET("", characterHandler.GetCharacters)
	character.GET("/:id", characterHandler.GetCharacter)
	character.POST("", characterHandler.CreateCharacter)
	character.PUT("/:id", characterHandler.UpdateCharacter)
	character.DELETE("/:id", characterHandler.DeleteCharacter)
}

func initializeUserRoutes(router *gin.Engine, userHandler *handler.UserHandler, publicPosts *middleware.IPLimiter) {
	user := router.Group("/user")
	user.POST("", publicPosts.Handler(), userHandler.CreateStandardUser)
}

func initializeAdminRoutes(router *gin.Engine, adminHandler *handler.AdminHandler, tokens *auth.Service, users auth.ActiveChecker) {
	admin := router.Group("/admin/user", auth.RequireUser(tokens, users), auth.RequireAdmin())
	admin.GET("", adminHandler.ListAccounts)
	admin.PATCH("/:id", adminHandler.SetActive)
}

func initializeAuthenticationRoutes(router *gin.Engine, authenticationHandler *handler.AuthenticationHandler, publicPosts *middleware.IPLimiter) {
	authenticate := router.Group("/authenticate")
	authenticate.POST("", publicPosts.Handler(), authenticationHandler.LoginUser)
}

func initializeHealthRoutes(router *gin.Engine, healthHandler *handler.HealthHandler) {
	router.GET("/health", healthHandler.GetAPIHealth)
	router.GET("/ready", healthHandler.GetReadiness)
}
