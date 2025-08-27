package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"test_auth/internal/config"
	"test_auth/internal/database"
	"test_auth/internal/handlers"
	"test_auth/internal/middleware"
	"test_auth/internal/repository"
	"test_auth/internal/service"

	_ "test_auth/docs" 

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
	"github.com/sirupsen/logrus"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Test Auth API
// @version 1.0
// @description High-performance scalable backend with JWT authentication
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	cfg := config.Load()
	setupLogging(cfg)
	logrus.WithField("config", cfg.SafeString()).Info("Application starting with configuration")
	logrus.Info("Connecting to databases...")

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to PostgreSQL")
	}
	defer db.Close()
	logrus.Info("PostgreSQL connection established")

	mongoClient, err := database.ConnectMongoDB(cfg)
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to MongoDB")
	}
	defer mongoClient.Disconnect(context.Background())
	logrus.Info("MongoDB connection established")

	redisClient := database.ConnectRedis(cfg)
	defer redisClient.Close()
	logrus.Info("Redis connection established")

	logrus.Info("Running database migrations...")
	if err := database.RunMigrations(db, cfg); err != nil {
		logrus.WithError(err).Fatal("Failed to run migrations")
	}
	logrus.Info("Database migrations completed successfully")

	userRepo := repository.NewUserRepository(db)
	tableRepo := repository.NewTableRepository(mongoClient, cfg.MongoDatabase)
	tokenRepo := repository.NewTokenRepository(redisClient)

	authService := service.NewAuthService(userRepo, tokenRepo, cfg.JWTSecret, cfg.JWTExpiration)
	tableService := service.NewTableService(tableRepo)

	authHandler := handlers.NewAuthHandler(authService)
	tableHandler := handlers.NewTableHandler(tableService)

	router := mux.NewRouter()

	router.Use(middleware.LoggingMiddleware)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	api := router.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/register", authHandler.Register).Methods("POST")
	api.HandleFunc("/login", authHandler.Login).Methods("POST")

	protected := api.PathPrefix("").Subrouter()
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))

	protected.HandleFunc("/logout", authHandler.Logout).Methods("POST")
	protected.HandleFunc("/tables", tableHandler.CreateTable).Methods("POST")
	protected.HandleFunc("/tables/{table_id}/rows", tableHandler.CreateRow).Methods("POST")
	protected.HandleFunc("/tables/{table_id}/rows", tableHandler.GetRows).Methods("GET")
	protected.HandleFunc("/tables/{table_id}/rows/{row_id}", tableHandler.UpdateRow).Methods("PUT")
	protected.HandleFunc("/tables/{table_id}/rows/{row_id}", tableHandler.DeleteRow).Methods("DELETE")

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler).Methods("GET")

	handler := c.Handler(router)

	srv := &http.Server{
		Addr:         cfg.ServerAddr(),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logrus.WithFields(logrus.Fields{
			"address": cfg.ServerAddr(),
			"port":    cfg.ServerPort,
			"host":    cfg.ServerHost,
		}).Info("Starting HTTP server")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.WithError(err).Fatal("Server failed to start")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutdown signal received, starting graceful shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.WithError(err).Fatal("Server forced to shutdown")
	}

	logrus.Info("Server stopped")
}

func setupLogging(cfg *config.Config) {
	switch strings.ToLower(cfg.LogLevel) {
	case "debug":
		logrus.SetLevel(logrus.DebugLevel)
	case "info":
		logrus.SetLevel(logrus.InfoLevel)
	case "warn", "warning":
		logrus.SetLevel(logrus.WarnLevel)
	case "error":
		logrus.SetLevel(logrus.ErrorLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
	}

	if cfg.LogLevel == "debug" {
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			ForceColors:     true,
		})
	} else {
		logrus.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	}

	logrus.SetReportCaller(false)

	logrus.Info("Logging configured successfully")
}
