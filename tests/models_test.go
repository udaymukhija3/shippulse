package tests

import (
	"testing"

	"github.com/shipment-tracker/service/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestShipmentGetLocation(t *testing.T) {
	shipment := &models.Shipment{
		CurrentLocationLat:     37.7749,
		CurrentLocationLon:     -122.4194,
		CurrentLocationAddress: "123 Main St",
		CurrentLocationCity:    "San Francisco",
		CurrentLocationCountry: "USA",
	}

	location := shipment.GetLocation()
	assert.Equal(t, 37.7749, location.Latitude)
	assert.Equal(t, -122.4194, location.Longitude)
	assert.Equal(t, "123 Main St", location.Address)
	assert.Equal(t, "San Francisco", location.City)
	assert.Equal(t, "USA", location.Country)
}

func TestShipmentSetLocation(t *testing.T) {
	shipment := &models.Shipment{}
	location := models.Location{
		Latitude:  40.7128,
		Longitude: -74.0060,
		Address:   "456 Broadway",
		City:      "New York",
		Country:   "USA",
	}

	shipment.SetLocation(location)
	assert.Equal(t, 40.7128, shipment.CurrentLocationLat)
	assert.Equal(t, -74.0060, shipment.CurrentLocationLon)
	assert.Equal(t, "456 Broadway", shipment.CurrentLocationAddress)
	assert.Equal(t, "New York", shipment.CurrentLocationCity)
	assert.Equal(t, "USA", shipment.CurrentLocationCountry)
}

func TestShipmentStatus(t *testing.T) {
	testCases := []struct {
		status   models.ShipmentStatus
		expected string
	}{
		{models.StatusPending, "PENDING"},
		{models.StatusPickedUp, "PICKED_UP"},
		{models.StatusInTransit, "IN_TRANSIT"},
		{models.StatusOutForDelivery, "OUT_FOR_DELIVERY"},
		{models.StatusDelivered, "DELIVERED"},
		{models.StatusFailed, "FAILED"},
		{models.StatusReturned, "RETURNED"},
	}

	for _, tc := range testCases {
		assert.Equal(t, tc.expected, string(tc.status))
	}
}

func TestUserRole(t *testing.T) {
	testCases := []struct {
		role     models.UserRole
		expected string
	}{
		{models.RoleCustomer, "customer"},
		{models.RoleAdmin, "admin"},
		{models.RoleCourier, "courier"},
	}

	for _, tc := range testCases {
		assert.Equal(t, tc.expected, string(tc.role))
	}
}
