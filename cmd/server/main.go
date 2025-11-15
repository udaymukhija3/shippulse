package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/shipment-tracker/service/internal/auth"
	"github.com/shipment-tracker/service/internal/config"
	grpcHandler "github.com/shipment-tracker/service/internal/grpc"
	httpHandler "github.com/shipment-tracker/service/internal/http"
	"github.com/shipment-tracker/service/internal/repository"
	"github.com/shipment-tracker/service/internal/service"
	"github.com/shipment-tracker/service/internal/websocket"
	pb "github.com/shipment-tracker/service/pkg/proto"
	"google.golang.org/grpc"
)

func main() {
	// Load configuration
	cfg := config.Load()
	log.Printf("Starting Shipment Tracker Service...")
	log.Printf("Server: http://%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("gRPC: :%s", cfg.GRPC.Port)
	log.Printf("Prometheus: http://%s:%s%s", cfg.Server.Host, cfg.Prometheus.Port, cfg.Prometheus.Path)

	// Initialize PostgreSQL
	db, err := repository.NewPostgresRepository(
		cfg.Database.GetDSN(),
		cfg.Database.MaxOpenConns,
		cfg.Database.MaxIdleConns,
	)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to PostgreSQL")

	// Initialize Redis
	cache, err := repository.NewRedisCache(
		cfg.Redis.GetRedisAddr(),
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.TTL,
	)
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer cache.Close()
	log.Println("Connected to Redis")

	// Initialize JWT service
	jwtService := auth.NewJWTService(
		cfg.JWT.SecretKey,
		cfg.JWT.ExpirationTime,
		cfg.JWT.Issuer,
	)

	// Initialize services
	shipmentService := service.NewShipmentService(db, cache)
	userService := service.NewUserService(db, jwtService)

	// Initialize anomaly detection service
	anomalyService := service.NewAnomalyDetectionService(
		db,
		5*time.Minute, // Check every 5 minutes
		2*time.Hour,   // Mark as anomaly if no updates for 2 hours
	)

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(cache)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go wsHub.Run(ctx)
	log.Println("WebSocket hub started")

	// Start anomaly detection service
	go anomalyService.Start(ctx)
	log.Println("Anomaly detection service started")

	// Initialize HTTP server
	httpHandlers := httpHandler.NewHandler(shipmentService, userService)
	router := httpHandler.SetupRouter(httpHandlers, jwtService, wsHub)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Initialize gRPC server
	grpcServer := grpc.NewServer()
	grpcShipmentServer := grpcHandler.NewShipmentServer(shipmentService)
	pb.RegisterShipmentServiceServer(grpcServer, grpcShipmentServer)

	grpcListener, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPC.Port))
	if err != nil {
		log.Fatalf("Failed to listen for gRPC: %v", err)
	}

	// Initialize Prometheus metrics server
	promServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Prometheus.Port),
		Handler: promhttp.Handler(),
	}

	// Start servers
	go func() {
		log.Printf("HTTP server listening on %s:%s", cfg.Server.Host, cfg.Server.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	go func() {
		log.Printf("gRPC server listening on :%s", cfg.GRPC.Port)
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatalf("gRPC server error: %v", err)
		}
	}()

	go func() {
		log.Printf("Prometheus metrics server listening on :%s%s", cfg.Prometheus.Port, cfg.Prometheus.Path)
		if err := promServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Prometheus server error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the servers
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down servers...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Shutdown HTTP server
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	// Shutdown Prometheus server
	if err := promServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("Prometheus server shutdown error: %v", err)
	}

	// Shutdown gRPC server
	grpcServer.GracefulStop()

	// Cancel WebSocket hub context
	cancel()

	log.Println("Servers stopped")
}
