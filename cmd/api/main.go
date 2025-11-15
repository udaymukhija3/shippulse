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
	"github.com/shippulse/service/internal/config"
	"github.com/shippulse/service/pkg/api"
	"github.com/shippulse/service/pkg/cache"
	"github.com/shippulse/service/pkg/db"
	"github.com/shippulse/service/pkg/grpc"
	"github.com/shippulse/service/pkg/middleware"
	pb "github.com/shippulse/service/pkg/proto"
	grpcServer "google.golang.org/grpc"
)

func main() {
	// Load configuration
	cfg := config.Load()
	log.Printf("Starting ShipPulse API Service...")
	log.Printf("HTTP Server: http://%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("gRPC Server: :%s", cfg.GRPC.Port)
	log.Printf("Prometheus Metrics: http://%s:%s%s", cfg.Server.Host, cfg.Prometheus.Port, cfg.Prometheus.Path)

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

	// Initialize Redis
	cacheRepo, err := cache.NewRedisCache(
		cfg.Redis.GetRedisAddr(),
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.TTL,
	)
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer cacheRepo.Close()
	log.Println("Connected to Redis")

	// Initialize JWT service
	jwtService := middleware.NewJWTService(
		cfg.JWT.SecretKey,
		cfg.JWT.ExpirationTime,
		cfg.JWT.Issuer,
	)

	// Initialize services
	shipmentService := api.NewShipmentService(dbRepo, cacheRepo)
	userService := api.NewUserService(dbRepo, jwtService)

	// Initialize WebSocket hub
	wsHub := api.NewHub(cacheRepo)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go wsHub.Run(ctx)
	log.Println("WebSocket hub started")

	// Initialize HTTP server
	httpHandlers := api.NewHandler(shipmentService, userService)
	router := api.SetupRouter(httpHandlers, jwtService, wsHub)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Initialize gRPC server
	grpcSrv := grpcServer.NewServer()
	grpcShipmentServer := grpc.NewShipmentServer(shipmentService)
	pb.RegisterShipmentServiceServer(grpcSrv, grpcShipmentServer)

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
		if err := grpcSrv.Serve(grpcListener); err != nil {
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
	grpcSrv.GracefulStop()

	// Cancel WebSocket hub context
	cancel()

	log.Println("Servers stopped")
}
