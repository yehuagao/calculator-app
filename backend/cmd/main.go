package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

"github.com/calculator-app/backend/proto/calculator/v1/calculatorv1connect"
	"github.com/calculator-app/backend/internal/handler"
	"github.com/calculator-app/backend/internal/service"
	"github.com/calculator-app/backend/pkg/logging"
	"go.uber.org/zap"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

const (
	version = "1.0.0"
)

func main() {
	// Initialize logger
	if err := logging.InitLogger(true); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logging.Sync()
	
	logger := logging.GetLogger()
	logger.Info("Starting calculator service", zap.String("version", version))

	// Create service and handler
	calculatorService := service.NewCalculatorService(logger)
	calculatorHandler := handler.NewCalculatorHandler(calculatorService, logger, version)

	// Create HTTP server with Connect
	mux := http.NewServeMux()
	
	// Register calculator service
	path, handler := calculatorv1connect.NewCalculatorServiceHandler(calculatorHandler)
	mux.Handle(path, handler)

	// Add health endpoint for Docker health checks
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"calculator","version":"` + version + `"}`))
	})

	// Add CORS middleware for web clients
	corsHandler := withCORS(mux)

	// Configure server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: h2c.NewHandler(corsHandler, &http2.Server{}),
	}

	logger.Info("Server starting", zap.String("port", port))

	// Start server in a goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Server shutting down...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	} else {
		logger.Info("Server exited gracefully")
	}
}

// withCORS adds CORS headers to allow web clients to access the API
func withCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Connect-Protocol-Version, Connect-Timeout-Ms")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		h.ServeHTTP(w, r)
	})
}
