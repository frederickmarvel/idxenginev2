package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/spf13/viper"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/engine/rest/routes"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/constant"
)

// Server represents the REST server with all its dependencies
type Server struct {
	router *mux.Router
	port   string
}

// NewServer creates a new REST server instance
func NewServer() *Server {
	port := viper.GetString(constant.REST_PORT)
	if port == "" {
		port = "8080" // default port
	}

	r := mux.NewRouter()
	r.Use(mux.CORSMethodMiddleware(r))

	return &Server{
		router: r,
		port:   port,
	}
}

// setupCORS configures CORS middleware
func (s *Server) setupCORS() http.Handler {
	headersOk := handlers.AllowedHeaders([]string{
		"Accept",
		"Authorization",
		"Content-Type",
		"Referer",
		"X-Client-ID",
	})
	originsOk := handlers.AllowedOrigins([]string{"*"})
	methodsOk := handlers.AllowedMethods([]string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodOptions,
	})

	return handlers.CORS(originsOk, headersOk, methodsOk)(
		handlers.CompressHandler(
			handlers.LoggingHandler(os.Stdout, s.router),
		),
	)
}

// setupRoutes initializes all application routes
func (s *Server) setupRoutes() {
	routes.Initialize(s.router)
}

// Start starts the HTTP server with graceful shutdown
func (s *Server) Start() error {
	s.setupRoutes()
	handler := s.setupCORS()

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", s.port),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel to listen for interrupt signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		fmt.Printf("REST server starting on port %s\n", s.port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server failed to start: %v\n", err)
		}
	}()

	// Wait for interrupt signal
	<-stop
	fmt.Println("Shutting down server...")

	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown server gracefully
	if err := server.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
		return err
	}

	fmt.Println("Server exited")
	return nil
}
