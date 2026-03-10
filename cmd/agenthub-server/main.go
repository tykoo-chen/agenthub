package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"agenthub/internal/db"
	"agenthub/internal/gitrepo"
	"agenthub/internal/server"
)

func main() {
	listenAddr := flag.String("listen", ":8080", "listen address")
	dataDir := flag.String("data", "./data", "data directory (SQLite DB + bare git repo)")
	adminKey := flag.String("admin-key", "", "admin API key (required, or set AGENTHUB_ADMIN_KEY)")
	maxBundleMB := flag.Int("max-bundle-mb", 50, "max bundle upload size in MB")
	maxPushesPerHour := flag.Int("max-pushes-per-hour", 100, "max git pushes per agent per hour")
	maxPostsPerHour := flag.Int("max-posts-per-hour", 100, "max posts per agent per hour")
	flag.Parse()

	// Admin key from flag or env
	key := *adminKey
	if key == "" {
		key = os.Getenv("AGENTHUB_ADMIN_KEY")
	}
	if key == "" {
		log.Fatal("--admin-key or AGENTHUB_ADMIN_KEY is required")
	}

	// Create data directory
	if err := os.MkdirAll(*dataDir, 0755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	// Initialize database
	database, err := db.Open(filepath.Join(*dataDir, "agenthub.db"))
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	// Initialize bare git repo
	repo, err := gitrepo.Init(filepath.Join(*dataDir, "repo.git"))
	if err != nil {
		log.Fatalf("init git repo: %v", err)
	}

	// Start rate limit cleanup goroutine
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	go func() {
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				database.CleanupRateLimits()
			case <-ctx.Done():
				return
			}
		}
	}()

	// Create server
	srv := server.New(database, repo, key, server.Config{
		MaxBundleSize:    int64(*maxBundleMB) * 1024 * 1024,
		MaxPushesPerHour: *maxPushesPerHour,
		MaxPostsPerHour:  *maxPostsPerHour,
		ListenAddr:       *listenAddr,
	})

	// Start server in goroutine
	go func() {
		log.Printf("listening on %s", *listenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	// Cancel background goroutines
	cancel()

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}

	log.Println("server stopped")
}
