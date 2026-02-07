package web

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"project/config"
	"project/db"
	"project/handlers"
	"project/middleware"
	"strings"
	"syscall"
	"time"
)

func StartServer() {
	config.Load()
	db.InitDB()

	server := createServer()
	runServer(server)
}

func createServer() *http.Server {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/health", handlers.HealthCheck)

	// Register all generated API routes
	handlers.RegisterRoutes(mux)

	// SPA handler (serves dist/ and fallback to index.html)
	mux.HandleFunc("/", spaHandler)

	return &http.Server{
		Addr:         ":" + config.Cfg.Port,
		Handler:      middleware.Chain(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func spaHandler(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	// Try to serve static file from dist directory
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}

	// Try to open the file
	file, err := http.Dir("./dist").Open(path)
	if err != nil {
		// Fallback to index.html for SPA routing
		file, err = http.Dir("./dist").Open("index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()

		// Serve index.html
		stat, _ := file.Stat()
		http.ServeContent(w, r, "index.html", stat.ModTime(), file)
		return
	}
	defer file.Close()

	// Serve the requested file
	stat, _ := file.Stat()
	http.ServeContent(w, r, path, stat.ModTime(), file)
}

func runServer(server *http.Server) {
	go func() {
		log.Printf("Server starting on port %s", config.Cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
