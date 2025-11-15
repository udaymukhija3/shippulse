package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/shipment-tracker/service/internal/metrics"
	"github.com/shipment-tracker/service/internal/repository"
)

// AnomalyDetectionService handles anomaly detection for shipments
type AnomalyDetectionService struct {
	db                *repository.PostgresRepository
	checkInterval     time.Duration
	staleThreshold    time.Duration
}

// NewAnomalyDetectionService creates a new anomaly detection service
func NewAnomalyDetectionService(db *repository.PostgresRepository, checkInterval, staleThreshold time.Duration) *AnomalyDetectionService {
	return &AnomalyDetectionService{
		db:             db,
		checkInterval:  checkInterval,
		staleThreshold: staleThreshold,
	}
}

// Start begins the anomaly detection background goroutine
func (s *AnomalyDetectionService) Start(ctx context.Context) {
	ticker := time.NewTicker(s.checkInterval)
	defer ticker.Stop()

	log.Printf("Anomaly detection service started (check interval: %v, stale threshold: %v)", s.checkInterval, s.staleThreshold)

	// Run initial check
	s.detectAnomalies(ctx)

	for {
		select {
		case <-ticker.C:
			s.detectAnomalies(ctx)
		case <-ctx.Done():
			log.Println("Anomaly detection service stopped")
			return
		}
	}
}

// detectAnomalies checks for stale shipments and marks them as anomalies
func (s *AnomalyDetectionService) detectAnomalies(ctx context.Context) {
	staleShipments, err := s.db.GetStaleShipments(ctx, s.staleThreshold)
	if err != nil {
		log.Printf("Error fetching stale shipments: %v", err)
		return
	}

	if len(staleShipments) == 0 {
		log.Println("No stale shipments found")
		return
	}

	log.Printf("Found %d stale shipments", len(staleShipments))

	for _, shipment := range staleShipments {
		// Mark shipment as anomaly
		if err := s.db.MarkShipmentAsAnomaly(ctx, shipment.TrackingNumber); err != nil {
			log.Printf("Error marking shipment %s as anomaly: %v", shipment.TrackingNumber, err)
			continue
		}

		// Increment delay metric
		metrics.RecordShipmentDelay()

		// Calculate how long it's been since last update
		timeSinceUpdate := time.Since(shipment.UpdatedAt)

		log.Printf("Anomaly detected: Shipment %s has not been updated for %v (status: %s, courier: %s)",
			shipment.TrackingNumber,
			timeSinceUpdate.Round(time.Minute),
			shipment.Status,
			shipment.CourierID,
		)
	}

	log.Printf("Successfully marked %d shipments as anomalies", len(staleShipments))
}

// GetAnomalyStats returns statistics about anomalies
func (s *AnomalyDetectionService) GetAnomalyStats(ctx context.Context) (map[string]interface{}, error) {
	// This could be expanded to provide more detailed statistics
	staleShipments, err := s.db.GetStaleShipments(ctx, s.staleThreshold)
	if err != nil {
		return nil, fmt.Errorf("failed to get stale shipments: %w", err)
	}

	stats := map[string]interface{}{
		"stale_shipments_count": len(staleShipments),
		"stale_threshold":       s.staleThreshold.String(),
		"check_interval":        s.checkInterval.String(),
		"last_check":            time.Now().Format(time.RFC3339),
	}

	return stats, nil
}
