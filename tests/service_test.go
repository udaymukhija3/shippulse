package tests

import (
	"context"
	"testing"
	"time"

	"github.com/shipment-tracker/service/internal/models"
	"github.com/stretchr/testify/assert"
)

// MockPostgresRepository is a mock implementation of the PostgreSQL repository
type MockPostgresRepository struct {
	shipments map[string]*models.Shipment
	users     map[string]*models.User
	history   map[string][]*models.ShipmentHistory
}

func NewMockPostgresRepository() *MockPostgresRepository {
	return &MockPostgresRepository{
		shipments: make(map[string]*models.Shipment),
		users:     make(map[string]*models.User),
		history:   make(map[string][]*models.ShipmentHistory),
	}
}

func (m *MockPostgresRepository) CreateShipment(ctx context.Context, shipment *models.Shipment) error {
	shipment.ID = "mock-id"
	shipment.CreatedAt = time.Now()
	shipment.UpdatedAt = time.Now()
	m.shipments[shipment.TrackingNumber] = shipment
	return nil
}

func (m *MockPostgresRepository) UpdateShipment(ctx context.Context, shipment *models.Shipment) error {
	if _, exists := m.shipments[shipment.TrackingNumber]; !exists {
		return nil // Will create
	}
	m.shipments[shipment.TrackingNumber] = shipment
	return nil
}

func (m *MockPostgresRepository) GetShipmentByTrackingNumber(ctx context.Context, trackingNumber string) (*models.Shipment, error) {
	shipment, exists := m.shipments[trackingNumber]
	if !exists {
		return nil, nil
	}
	return shipment, nil
}

func (m *MockPostgresRepository) GetStaleShipments(ctx context.Context, duration time.Duration) ([]*models.Shipment, error) {
	var stale []*models.Shipment
	threshold := time.Now().Add(-duration)

	for _, shipment := range m.shipments {
		if shipment.UpdatedAt.Before(threshold) &&
		   !shipment.AnomalyFlag &&
		   shipment.Status != models.StatusDelivered &&
		   shipment.Status != models.StatusFailed &&
		   shipment.Status != models.StatusReturned {
			stale = append(stale, shipment)
		}
	}
	return stale, nil
}

func (m *MockPostgresRepository) MarkShipmentAsAnomaly(ctx context.Context, trackingNumber string) error {
	if shipment, exists := m.shipments[trackingNumber]; exists {
		shipment.AnomalyFlag = true
	}
	return nil
}

// MockRedisCache is a mock implementation of the Redis cache
type MockRedisCache struct {
	cache map[string]*models.Shipment
}

func NewMockRedisCache() *MockRedisCache {
	return &MockRedisCache{
		cache: make(map[string]*models.Shipment),
	}
}

func (m *MockRedisCache) GetShipment(ctx context.Context, trackingNumber string) (*models.Shipment, error) {
	shipment, exists := m.cache[trackingNumber]
	if !exists {
		return nil, nil
	}
	return shipment, nil
}

func (m *MockRedisCache) SetShipment(ctx context.Context, shipment *models.Shipment) error {
	m.cache[shipment.TrackingNumber] = shipment
	return nil
}

func (m *MockRedisCache) PublishShipmentUpdate(ctx context.Context, shipment *models.Shipment) error {
	return nil
}

func TestShipmentServiceCreate(t *testing.T) {
	ctx := context.Background()
	mockDB := NewMockPostgresRepository()
	_ = NewMockRedisCache() // Cache not used in this test

	shipment := &models.Shipment{
		TrackingNumber: "TEST123",
		CourierID:      "COURIER1",
		Status:         models.StatusPending,
	}

	err := mockDB.CreateShipment(ctx, shipment)
	assert.NoError(t, err)
	assert.NotEmpty(t, shipment.ID)
	assert.False(t, shipment.CreatedAt.IsZero())
}

func TestAnomalyDetection(t *testing.T) {
	ctx := context.Background()
	mockDB := NewMockPostgresRepository()

	// Create a shipment that is 3 hours old (should be detected as anomaly)
	oldShipment := &models.Shipment{
		TrackingNumber: "OLD123",
		CourierID:      "COURIER1",
		Status:         models.StatusInTransit,
		UpdatedAt:      time.Now().Add(-3 * time.Hour),
		AnomalyFlag:    false,
	}
	mockDB.shipments[oldShipment.TrackingNumber] = oldShipment

	// Create a recent shipment (should NOT be detected)
	recentShipment := &models.Shipment{
		TrackingNumber: "RECENT123",
		CourierID:      "COURIER1",
		Status:         models.StatusInTransit,
		UpdatedAt:      time.Now().Add(-1 * time.Hour),
		AnomalyFlag:    false,
	}
	mockDB.shipments[recentShipment.TrackingNumber] = recentShipment

	// Get stale shipments (threshold: 2 hours)
	staleShipments, err := mockDB.GetStaleShipments(ctx, 2*time.Hour)
	assert.NoError(t, err)
	assert.Len(t, staleShipments, 1)
	assert.Equal(t, "OLD123", staleShipments[0].TrackingNumber)

	// Mark as anomaly
	err = mockDB.MarkShipmentAsAnomaly(ctx, oldShipment.TrackingNumber)
	assert.NoError(t, err)
	assert.True(t, oldShipment.AnomalyFlag)
}

func TestCacheFallback(t *testing.T) {
	ctx := context.Background()
	mockDB := NewMockPostgresRepository()
	mockCache := NewMockRedisCache()

	// Create shipment in DB only
	shipment := &models.Shipment{
		TrackingNumber: "TEST456",
		CourierID:      "COURIER1",
		Status:         models.StatusInTransit,
	}
	mockDB.CreateShipment(ctx, shipment)

	// Try to get from cache first (should be nil)
	cachedShipment, err := mockCache.GetShipment(ctx, "TEST456")
	assert.NoError(t, err)
	assert.Nil(t, cachedShipment)

	// Fallback to database
	dbShipment, err := mockDB.GetShipmentByTrackingNumber(ctx, "TEST456")
	assert.NoError(t, err)
	assert.NotNil(t, dbShipment)
	assert.Equal(t, "TEST456", dbShipment.TrackingNumber)

	// Update cache
	err = mockCache.SetShipment(ctx, dbShipment)
	assert.NoError(t, err)

	// Now get from cache (should succeed)
	cachedShipment, err = mockCache.GetShipment(ctx, "TEST456")
	assert.NoError(t, err)
	assert.NotNil(t, cachedShipment)
	assert.Equal(t, "TEST456", cachedShipment.TrackingNumber)
}
