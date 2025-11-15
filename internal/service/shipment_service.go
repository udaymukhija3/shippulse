package service

import (
	"context"
	"fmt"
	"time"

	"github.com/shipment-tracker/service/internal/models"
	"github.com/shipment-tracker/service/internal/repository"
)

// ShipmentService handles shipment business logic
type ShipmentService struct {
	db    *repository.PostgresRepository
	cache *repository.RedisCache
}

// NewShipmentService creates a new shipment service
func NewShipmentService(db *repository.PostgresRepository, cache *repository.RedisCache) *ShipmentService {
	return &ShipmentService{
		db:    db,
		cache: cache,
	}
}

// CreateShipment creates a new shipment
func (s *ShipmentService) CreateShipment(ctx context.Context, shipment *models.Shipment) error {
	// Create in database
	if err := s.db.CreateShipment(ctx, shipment); err != nil {
		return fmt.Errorf("failed to create shipment in database: %w", err)
	}

	// Cache the shipment
	if err := s.cache.SetShipment(ctx, shipment); err != nil {
		// Log error but don't fail - cache is not critical
		fmt.Printf("Warning: failed to cache shipment: %v\n", err)
	}

	// Create initial history record
	history := &models.ShipmentHistory{
		ShipmentID:             shipment.ID,
		TrackingNumber:         shipment.TrackingNumber,
		Status:                 shipment.Status,
		LocationLat:            shipment.CurrentLocationLat,
		LocationLon:            shipment.CurrentLocationLon,
		LocationAddress:        shipment.CurrentLocationAddress,
		LocationCity:           shipment.CurrentLocationCity,
		LocationCountry:        shipment.CurrentLocationCountry,
		Notes:                  shipment.Notes,
		EstimatedDeliveryHours: shipment.EstimatedDeliveryHours,
		Timestamp:              time.Now(),
	}
	if err := s.db.CreateShipmentHistory(ctx, history); err != nil {
		fmt.Printf("Warning: failed to create shipment history: %v\n", err)
	}

	// Publish update to WebSocket subscribers
	if err := s.cache.PublishShipmentUpdate(ctx, shipment); err != nil {
		fmt.Printf("Warning: failed to publish shipment update: %v\n", err)
	}

	return nil
}

// UpdateShipment updates an existing shipment
func (s *ShipmentService) UpdateShipment(ctx context.Context, trackingNumber string, update *models.Shipment) error {
	// Get existing shipment to get ID for history
	existing, err := s.GetShipment(ctx, trackingNumber)
	if err != nil {
		return fmt.Errorf("failed to get existing shipment: %w", err)
	}
	if existing == nil {
		// If shipment doesn't exist, create it
		update.TrackingNumber = trackingNumber
		return s.CreateShipment(ctx, update)
	}

	// Update tracking number and ID from existing shipment
	update.TrackingNumber = trackingNumber
	update.ID = existing.ID

	// Update in database
	if err := s.db.UpdateShipment(ctx, update); err != nil {
		return fmt.Errorf("failed to update shipment in database: %w", err)
	}

	// Update cache
	if err := s.cache.SetShipment(ctx, update); err != nil {
		fmt.Printf("Warning: failed to update cache: %v\n", err)
	}

	// Create history record
	history := &models.ShipmentHistory{
		ShipmentID:             update.ID,
		TrackingNumber:         update.TrackingNumber,
		Status:                 update.Status,
		LocationLat:            update.CurrentLocationLat,
		LocationLon:            update.CurrentLocationLon,
		LocationAddress:        update.CurrentLocationAddress,
		LocationCity:           update.CurrentLocationCity,
		LocationCountry:        update.CurrentLocationCountry,
		Notes:                  update.Notes,
		EstimatedDeliveryHours: update.EstimatedDeliveryHours,
		Timestamp:              time.Now(),
	}
	if err := s.db.CreateShipmentHistory(ctx, history); err != nil {
		fmt.Printf("Warning: failed to create shipment history: %v\n", err)
	}

	// Publish update to WebSocket subscribers
	if err := s.cache.PublishShipmentUpdate(ctx, update); err != nil {
		fmt.Printf("Warning: failed to publish shipment update: %v\n", err)
	}

	return nil
}

// GetShipment retrieves a shipment by tracking number (cache-first)
func (s *ShipmentService) GetShipment(ctx context.Context, trackingNumber string) (*models.Shipment, error) {
	// Try cache first
	shipment, err := s.cache.GetShipment(ctx, trackingNumber)
	if err != nil {
		fmt.Printf("Warning: cache error: %v\n", err)
	}
	if shipment != nil {
		return shipment, nil
	}

	// Fallback to database
	shipment, err = s.db.GetShipmentByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipment from database: %w", err)
	}

	// Update cache
	if shipment != nil {
		if err := s.cache.SetShipment(ctx, shipment); err != nil {
			fmt.Printf("Warning: failed to cache shipment: %v\n", err)
		}
	}

	return shipment, nil
}

// ListShipments retrieves shipments with pagination
func (s *ShipmentService) ListShipments(ctx context.Context, limit, offset int) ([]*models.Shipment, error) {
	return s.db.ListShipments(ctx, limit, offset)
}

// GetShipmentHistory retrieves the history of a shipment
func (s *ShipmentService) GetShipmentHistory(ctx context.Context, trackingNumber string) ([]*models.ShipmentHistory, error) {
	return s.db.GetShipmentHistory(ctx, trackingNumber)
}
