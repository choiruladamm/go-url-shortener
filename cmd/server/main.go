package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/choiruladamm/url-shortener/internal/config"
	"github.com/choiruladamm/url-shortener/internal/handler"
	"github.com/choiruladamm/url-shortener/internal/middleware"
	"github.com/choiruladamm/url-shortener/internal/repository"
	"github.com/choiruladamm/url-shortener/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/choiruladamm/url-shortener/docs"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	db, err := cfg.OpenDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Connected to database")

	// Run migrations
	if err := cfg.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	log.Println("Migrations completed")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	urlRepo := repository.NewURLRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)
	urlService := service.NewURLService(urlRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	urlHandler := handler.NewURLHandler(urlService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Setup router
	router := setupRouter(authHandler, urlHandler, authMiddleware, cfg)

	// Create server
	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func setupRouter(
	authHandler *handler.AuthHandler,
	urlHandler *handler.URLHandler,
	authMiddleware *middleware.AuthMiddleware,
	cfg *config.Config,
) *gin.Engine {
	// Set Gin mode
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Swagger docs
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.NewHandler()))

	// API routes
	api := router.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", middleware.RateLimit(5, time.Minute), authHandler.Login)
			auth.POST("/register", middleware.RateLimit(3, time.Minute), authHandler.Register)
			auth.GET("/me", authMiddleware.RequireAuth(), authHandler.Me)
		}

		// URL routes
		urls := api.Group("/urls")
		{
			// Public - redirect
			urls.GET("/:code", urlHandler.RedirectURL)

			// Protected - CRUD operations
			urls.POST("", authMiddleware.RequireAuth(), urlHandler.CreateURL)
			urls.GET("", authMiddleware.RequireAuth(), urlHandler.ListURLs)
			urls.DELETE("/:id", authMiddleware.RequireAuth(), urlHandler.DeleteURL)
		}

		// Stats endpoint - separate path to avoid wildcard conflict
		api.GET("/urls/stats/:id", authMiddleware.RequireAuth(), urlHandler.GetStats)
	}

	return router
}
