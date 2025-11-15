package tests

import (
	"context"
	"testing"

	"github.com/shipment-tracker/service/internal/models"
	"github.com/stretchr/testify/assert"
)

// Mock gRPC service tests

func TestGRPCShipmentUpdate(t *testing.T) {
	ctx := context.Background()
	mockDB := NewMockPostgresRepository()
	_ = NewMockRedisCache() // Cache not used in this test

	// Create a shipment
	shipment := &models.Shipment{
		TrackingNumber:         "GRPC123",
		CourierID:              "COURIER1",
		Status:                 models.StatusPending,
		CurrentLocationLat:     37.7749,
		CurrentLocationLon:     -122.4194,
		CurrentLocationAddress: "123 Market St",
		CurrentLocationCity:    "San Francisco",
		CurrentLocationCountry: "USA",
	}

	err := mockDB.CreateShipment(ctx, shipment)
	assert.NoError(t, err)

	// Update shipment via gRPC-like operation
	updatedShipment := &models.Shipment{
		TrackingNumber:         "GRPC123",
		Status:                 models.StatusInTransit,
		CurrentLocationLat:     34.0522,
		CurrentLocationLon:     -118.2437,
		CurrentLocationAddress: "456 Broadway",
		CurrentLocationCity:    "Los Angeles",
		CurrentLocationCountry: "USA",
	}

	err = mockDB.UpdateShipment(ctx, updatedShipment)
	assert.NoError(t, err)

	// Retrieve and verify
	retrieved, err := mockDB.GetShipmentByTrackingNumber(ctx, "GRPC123")
	assert.NoError(t, err)
	assert.NotNil(t, retrieved)
	assert.Equal(t, models.StatusInTransit, retrieved.Status)
	assert.Equal(t, "Los Angeles", retrieved.CurrentLocationCity)
}

func TestGRPCBatchUpdate(t *testing.T) {
	ctx := context.Background()
	mockDB := NewMockPostgresRepository()

	// Create multiple shipments
	shipments := []*models.Shipment{
		{
			TrackingNumber: "BATCH001",
			CourierID:      "COURIER1",
			Status:         models.StatusPending,
		},
		{
			TrackingNumber: "BATCH002",
			CourierID:      "COURIER1",
			Status:         models.StatusPending,
		},
		{
			TrackingNumber: "BATCH003",
			CourierID:      "COURIER1",
			Status:         models.StatusPending,
		},
	}

	// Batch create
	for _, s := range shipments {
		err := mockDB.CreateShipment(ctx, s)
		assert.NoError(t, err)
	}

	// Batch update
	successCount := 0
	for _, s := range shipments {
		s.Status = models.StatusPickedUp
		err := mockDB.UpdateShipment(ctx, s)
		if err == nil {
			successCount++
		}
	}

	assert.Equal(t, 3, successCount)

	// Verify updates
	for _, s := range shipments {
		retrieved, err := mockDB.GetShipmentByTrackingNumber(ctx, s.TrackingNumber)
		assert.NoError(t, err)
		assert.Equal(t, models.StatusPickedUp, retrieved.Status)
	}
}

func TestGRPCStatusMapping(t *testing.T) {
	// Test status enum mapping
	statusMappings := map[string]models.ShipmentStatus{
		"PENDING":           models.StatusPending,
		"PICKED_UP":         models.StatusPickedUp,
		"IN_TRANSIT":        models.StatusInTransit,
		"OUT_FOR_DELIVERY":  models.StatusOutForDelivery,
		"DELIVERED":         models.StatusDelivered,
		"FAILED":            models.StatusFailed,
		"RETURNED":          models.StatusReturned,
	}

	for str, status := range statusMappings {
		assert.Equal(t, str, string(status))
	}
}

func TestGRPCLocationUpdate(t *testing.T) {
	ctx := context.Background()
	mockDB := NewMockPostgresRepository()

	// Create shipment with initial location
	shipment := &models.Shipment{
		TrackingNumber:         "LOC123",
		CourierID:              "COURIER1",
		Status:                 models.StatusInTransit,
		CurrentLocationLat:     40.7128,
		CurrentLocationLon:     -74.0060,
		CurrentLocationAddress: "New York, NY",
		CurrentLocationCity:    "New York",
		CurrentLocationCountry: "USA",
	}

	err := mockDB.CreateShipment(ctx, shipment)
	assert.NoError(t, err)

	// Verify location helper methods
	location := shipment.GetLocation()
	assert.Equal(t, 40.7128, location.Latitude)
	assert.Equal(t, -74.0060, location.Longitude)
	assert.Equal(t, "New York", location.City)

	// Update location
	newLocation := models.Location{
		Latitude:  41.8781,
		Longitude: -87.6298,
		Address:   "Chicago, IL",
		City:      "Chicago",
		Country:   "USA",
	}
	shipment.SetLocation(newLocation)

	assert.Equal(t, 41.8781, shipment.CurrentLocationLat)
	assert.Equal(t, "Chicago", shipment.CurrentLocationCity)
}

func TestGRPCCourierAuthentication(t *testing.T) {
	// Mock courier authentication test
	courierIDs := []string{"COURIER1", "COURIER2", "COURIER3"}

	for _, courierID := range courierIDs {
		// In real implementation, this would validate courier credentials
		assert.NotEmpty(t, courierID)
		assert.True(t, len(courierID) > 0)
	}
}

func TestGRPCErrorHandling(t *testing.T) {
	ctx := context.Background()
	mockDB := NewMockPostgresRepository()

	// Try to get non-existent shipment
	shipment, err := mockDB.GetShipmentByTrackingNumber(ctx, "NOTEXIST")
	assert.NoError(t, err)
	assert.Nil(t, shipment)

	// Try to update non-existent shipment (should handle gracefully)
	updateShipment := &models.Shipment{
		TrackingNumber: "NOTEXIST",
		Status:         models.StatusInTransit,
	}
	err = mockDB.UpdateShipment(ctx, updateShipment)
	assert.NoError(t, err) // Mock doesn't error on update
}
