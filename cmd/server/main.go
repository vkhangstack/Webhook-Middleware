package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/vkhangstack/webhook-middleware/config"
	"github.com/vkhangstack/webhook-middleware/internal/database"
	"github.com/vkhangstack/webhook-middleware/internal/handler"
	"github.com/vkhangstack/webhook-middleware/internal/logger"
	"github.com/vkhangstack/webhook-middleware/internal/middleware"
	"github.com/vkhangstack/webhook-middleware/internal/zalo"
)

func main() {
	// Load configuration from environment variables
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Println("Starting webhook middleware server...")
	log.Printf("Server configuration: Host=%s, Port=%d", cfg.Server.Host, cfg.Server.Port)

	// Ensure database directory exists
	dbDir := filepath.Dir(cfg.Database.Path)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
	}

	// Initialize database connection
	db, err := database.New(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run database migrations
	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// Initialize admin operator repository
	adminOperatorRepo := database.NewAdminOperatorRepository(db)

	// Initialize Logstash logger
	logstashLogger := logger.NewLogstashLogger(cfg.Logstash)
	defer logstashLogger.Close()

	// Initialize Zalo client
	zaloClient := zalo.NewClient(cfg.Zalo)

	// Initialize webhook handler
	webhookHandler := handler.NewWebhookHandler(logstashLogger, zaloClient, adminOperatorRepo)

	// Initialize secret key validator middleware
	authMiddleware := middleware.NewSecretKeyValidator(cfg.Server.SecretKey)

	// Setup HTTP routes
	mux := http.NewServeMux()

	// Health check endpoint (auth required)
	mux.Handle("/health", authMiddleware.Validate(http.HandlerFunc(webhookHandler.HealthCheck)))

	// Webhook endpoint (auth required)
	mux.Handle("/webhook", authMiddleware.Validate(http.HandlerFunc(webhookHandler.HandleWebhook)))

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Addr:         addr,
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server is listening on %s", addr)
		logstashLogger.LogInfo("Server started", map[string]interface{}{
			"address": addr,
		})
		adminOperator, err := adminOperatorRepo.GetAll(100, 0)
		for _, adminOperator := range adminOperator {
			log.Printf(" - ID: %s, Zalo ID: %s, Name: %s", adminOperator.ID, adminOperator.ZaloID, adminOperator.Name)
		}
		if err != nil {
			log.Printf("Failed to get admin operators: %v", err)
		} else {
			log.Printf("Admin Operators: %+v", adminOperator)
		}
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	logstashLogger.LogInfo("Server shutting down", nil)

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
		logstashLogger.LogError("Server forced to shutdown", err, nil)
	}

	log.Println("Server stopped")
}

// loggingMiddleware logs all incoming requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a custom response writer to capture status code
		crw := &customResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Call the next handler
		next.ServeHTTP(crw, r)

		// Log the request
		duration := time.Since(start)
		log.Printf(
			"%s %s %s %d %s %s",
			r.Method,
			r.RequestURI,
			r.RemoteAddr,
			crw.statusCode,
			duration,
			string(r.UserAgent()),
		)
	})
}

// customResponseWriter wraps http.ResponseWriter to capture status code
type customResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (crw *customResponseWriter) WriteHeader(statusCode int) {
	crw.statusCode = statusCode
	crw.ResponseWriter.WriteHeader(statusCode)
}
