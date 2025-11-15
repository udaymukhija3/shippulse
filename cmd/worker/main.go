package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shippulse/service/internal/config"
	"github.com/shippulse/service/pkg/anomaly"
	"github.com/shippulse/service/pkg/db"
)

func main() {
	// Load configuration
	cfg := config.Load()
	log.Printf("Starting ShipPulse Anomaly Detection Worker...")

	// Initialize PostgreSQL
	dbRepo, err := db.NewPostgresRepository(
		cfg.Database.GetDSN(),
		cfg.Database.MaxOpenConns,
		cfg.Database.MaxIdleConns,
	)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbRepo.Close()
	log.Println("Connected to PostgreSQL")

	// Initialize anomaly detection service
	anomalyService := anomaly.NewDetectionService(
		dbRepo,
		5*time.Minute, // Check every 5 minutes
		2*time.Hour,   // Mark as anomaly if no updates for 2 hours
	)

	// Start anomaly detection service
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go anomalyService.Start(ctx)
	log.Println("Anomaly detection worker started")

	// Wait for interrupt signal to gracefully shut down the worker
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down worker...")

	// Cancel context to stop anomaly detection
	cancel()

	// Give the worker a moment to finish current operations
	time.Sleep(1 * time.Second)

	log.Println("Worker stopped")
}
