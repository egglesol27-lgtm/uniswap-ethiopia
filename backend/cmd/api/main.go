package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uniswap-ethiopia/backend/internal/config"
	"github.com/uniswap-ethiopia/backend/internal/database"
	"github.com/uniswap-ethiopia/backend/internal/middleware"
	"github.com/uniswap-ethiopia/backend/internal/modules/admin"
	"github.com/uniswap-ethiopia/backend/internal/modules/agreements"
	"github.com/uniswap-ethiopia/backend/internal/modules/auth"
	"github.com/uniswap-ethiopia/backend/internal/modules/matching"
	"github.com/uniswap-ethiopia/backend/internal/modules/messaging"
	"github.com/uniswap-ethiopia/backend/internal/modules/notifications"
	"github.com/uniswap-ethiopia/backend/internal/modules/preferences"
	"github.com/uniswap-ethiopia/backend/internal/modules/universities"
	"github.com/uniswap-ethiopia/backend/internal/platform/security"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()

	dbPool, err := database.Connect(startupCtx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer dbPool.Close()

	jwtService, err := security.NewJWTService(cfg.JWTAccessSecret, cfg.JWTAccessTTL)
	if err != nil {
		log.Fatalf("initialize access token service: %v", err)
	}

	authRepository := auth.NewRepository(dbPool)

	authService, err := auth.NewService(
		authRepository,
		jwtService,
		cfg.JWTRefreshTTL,
	)
	if err != nil {
		log.Fatalf("initialize authentication service: %v", err)
	}

	authHandler := auth.NewHTTPHandler(authService)

	recoveryRepository := auth.NewRecoveryRepository(dbPool)
	recoveryService := auth.NewRecoveryService(recoveryRepository, cfg)
	recoveryHandler := auth.NewRecoveryHTTPHandler(recoveryService)
	universityRepository := universities.NewRepository(dbPool)
	universityService := universities.NewService(universityRepository)
	universityHandler := universities.NewHandler(universityService)
	adminHandler := admin.NewHandler(dbPool)

	notificationHandler := notifications.NewHandler(dbPool)
	preferenceHandler := preferences.NewHandler(dbPool)
	agreementHandler := agreements.NewHandler(dbPool)
	matchingHandler := matching.NewHandler(dbPool)
	messagingHandler := messaging.NewHandler(dbPool)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/reset-password", recoveryHandler.ResetPasswordPage)
	router.GET("/api/v1/universities", universityHandler.List)
	router.GET("/api/v1/universities/:id/departments", universityHandler.ListDepartments)

	router.GET("/api/v1/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		if err := dbPool.Ping(ctx); err != nil {
			slog.Error("health check database ping failed", "error", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"database": "connected",
		})
	})

	publicAuthRoutes := router.Group("/api/v1/auth")
	publicAuthRoutes.POST("/register", authHandler.Register)
	publicAuthRoutes.POST("/login", authHandler.Login)
	publicAuthRoutes.POST("/refresh", authHandler.Refresh)

	publicAuthRoutes.POST("/password-recovery/request", recoveryHandler.RequestPasswordReset)
	publicAuthRoutes.POST("/password-reset/complete", recoveryHandler.CompletePasswordReset)
	protectedRoutes := router.Group("/api/v1")
	protectedRoutes.Use(middleware.Authenticate(jwtService))
	adminRecoveryRoutes := protectedRoutes.Group("")
	adminRecoveryRoutes.Use(middleware.RequireRoles("SYSTEM_ADMIN"))
	adminRecoveryRoutes.GET("/admin/officer-password-recovery-requests", recoveryHandler.ListOfficerRequests)
	adminRecoveryRoutes.POST("/admin/officer-password-recovery-requests/:id/send-reset-link", recoveryHandler.SendOfficerResetLink)
	protectedRoutes.GET("/admin/dashboard", adminHandler.Dashboard)
	protectedRoutes.GET("/admin/universities", adminHandler.ListUniversities)
	protectedRoutes.POST("/admin/universities", adminHandler.CreateUniversity)
	protectedRoutes.PUT("/admin/universities/:id", adminHandler.UpdateUniversity)
	protectedRoutes.PATCH("/admin/universities/:id/status", adminHandler.SetUniversityStatus)
	protectedRoutes.GET("/admin/officers", adminHandler.ListOfficers)
	protectedRoutes.POST("/admin/officers", adminHandler.CreateOfficer)
	protectedRoutes.PATCH("/admin/officers/:id/status", adminHandler.SetOfficerStatus)
	protectedRoutes.GET("/admin/universities/:id/departments", adminHandler.ListDepartments)
	protectedRoutes.POST("/admin/universities/:id/departments", adminHandler.CreateDepartment)
	protectedRoutes.PUT("/admin/departments/:id", adminHandler.UpdateDepartment)
	protectedRoutes.PATCH("/admin/departments/:id/status", adminHandler.SetDepartmentStatus)
	protectedRoutes.GET("/notifications", notificationHandler.List)
	protectedRoutes.PATCH("/notifications/:id/read", notificationHandler.MarkRead)
	protectedRoutes.PATCH("/notifications/read-all", notificationHandler.MarkAllRead)
	protectedRoutes.GET("/preferences/me", preferenceHandler.Get)
	protectedRoutes.PUT("/preferences/me", preferenceHandler.Save)
	protectedRoutes.GET("/matching", matchingHandler.Discover)
	protectedRoutes.POST("/agreements", agreementHandler.Create)
	protectedRoutes.GET("/agreements", agreementHandler.List)
	protectedRoutes.POST("/agreements/:id/decision", agreementHandler.Decide)

	// Student-only messaging routes.
	studentRoutes := protectedRoutes.Group("")
	studentRoutes.Use(middleware.RequireRoles("STUDENT"))
	studentRoutes.GET("/messages/conversations", messagingHandler.ListConversations)
	studentRoutes.GET("/messages/conversations/:agreementId", messagingHandler.ListMessages)
	studentRoutes.POST("/messages/conversations/:agreementId", messagingHandler.SendMessage)
	studentRoutes.PATCH("/messages/conversations/:agreementId/read", messagingHandler.MarkRead)

	protectedRoutes.GET("/agreements/university", agreementHandler.UniversityList)
	protectedRoutes.POST("/agreements/:id/university-decision", agreementHandler.UniversityDecide)

	protectedAuthRoutes := router.Group("/api/v1/auth")
	protectedAuthRoutes.Use(middleware.Authenticate(jwtService))
	protectedAuthRoutes.POST("/logout", authHandler.Logout)
	protectedAuthRoutes.GET("/me", authHandler.Me)
	protectedAuthRoutes.POST("/change-temporary-password", authHandler.ChangeTemporaryPassword)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.AppPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		slog.Info("API server starting", "port", cfg.AppPort, "environment", cfg.AppEnv)

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-serverErrors:
		log.Fatalf("API server failed: %v", err)
	case <-signalCtx.Done():
		slog.Info("shutdown signal received")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
		if closeErr := server.Close(); closeErr != nil {
			slog.Error("force close server failed", "error", closeErr)
		}
	}

	slog.Info("API server stopped")
}
