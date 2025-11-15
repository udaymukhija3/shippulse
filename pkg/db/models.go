package db

import (
	"time"
)

// ShipmentStatus represents the current status of a shipment
type ShipmentStatus string

const (
	StatusUnknown         ShipmentStatus = "UNKNOWN"
	StatusPending         ShipmentStatus = "PENDING"
	StatusPickedUp        ShipmentStatus = "PICKED_UP"
	StatusInTransit       ShipmentStatus = "IN_TRANSIT"
	StatusOutForDelivery  ShipmentStatus = "OUT_FOR_DELIVERY"
	StatusDelivered       ShipmentStatus = "DELIVERED"
	StatusFailed          ShipmentStatus = "FAILED"
	StatusReturned        ShipmentStatus = "RETURNED"
)

// Location represents a geographical location
type Location struct {
	Latitude  float64 `json:"latitude" db:"latitude"`
	Longitude float64 `json:"longitude" db:"longitude"`
	Address   string  `json:"address" db:"address"`
	City      string  `json:"city" db:"city"`
	Country   string  `json:"country" db:"country"`
}

// Shipment represents a shipment record
type Shipment struct {
	ID                      string         `json:"id" db:"id"`
	TrackingNumber          string         `json:"tracking_number" db:"tracking_number"`
	CourierID               string         `json:"courier_id" db:"courier_id"`
	Status                  ShipmentStatus `json:"status" db:"status"`
	CurrentLocationLat      float64        `json:"current_location_lat" db:"current_location_lat"`
	CurrentLocationLon      float64        `json:"current_location_lon" db:"current_location_lon"`
	CurrentLocationAddress  string         `json:"current_location_address" db:"current_location_address"`
	CurrentLocationCity     string         `json:"current_location_city" db:"current_location_city"`
	CurrentLocationCountry  string         `json:"current_location_country" db:"current_location_country"`
	Notes                   string         `json:"notes" db:"notes"`
	EstimatedDeliveryHours  float64        `json:"estimated_delivery_hours" db:"estimated_delivery_hours"`
	AnomalyFlag             bool           `json:"anomaly_flag" db:"anomaly_flag"`
	CreatedAt               time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt               time.Time      `json:"updated_at" db:"updated_at"`
}

// ShipmentHistory represents a historical record of shipment status changes
type ShipmentHistory struct {
	ID                      string         `json:"id" db:"id"`
	ShipmentID              string         `json:"shipment_id" db:"shipment_id"`
	TrackingNumber          string         `json:"tracking_number" db:"tracking_number"`
	Status                  ShipmentStatus `json:"status" db:"status"`
	LocationLat             float64        `json:"location_lat" db:"location_lat"`
	LocationLon             float64        `json:"location_lon" db:"location_lon"`
	LocationAddress         string         `json:"location_address" db:"location_address"`
	LocationCity            string         `json:"location_city" db:"location_city"`
	LocationCountry         string         `json:"location_country" db:"location_country"`
	Notes                   string         `json:"notes" db:"notes"`
	EstimatedDeliveryHours  float64        `json:"estimated_delivery_hours" db:"estimated_delivery_hours"`
	Timestamp               time.Time      `json:"timestamp" db:"timestamp"`
}

// GetLocation returns the current location as a Location object
func (s *Shipment) GetLocation() Location {
	return Location{
		Latitude:  s.CurrentLocationLat,
		Longitude: s.CurrentLocationLon,
		Address:   s.CurrentLocationAddress,
		City:      s.CurrentLocationCity,
		Country:   s.CurrentLocationCountry,
	}
}

// SetLocation sets the current location from a Location object
func (s *Shipment) SetLocation(loc Location) {
	s.CurrentLocationLat = loc.Latitude
	s.CurrentLocationLon = loc.Longitude
	s.CurrentLocationAddress = loc.Address
	s.CurrentLocationCity = loc.City
	s.CurrentLocationCountry = loc.Country
}

// UserRole represents the role of a user
type UserRole string

const (
	RoleCustomer UserRole = "customer"
	RoleAdmin    UserRole = "admin"
	RoleCourier  UserRole = "courier"
)

// User represents a user in the system
type User struct {
	ID           string    `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Role         UserRole  `json:"role" db:"role"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Username string   `json:"username" binding:"required"`
	Email    string   `json:"email" binding:"required,email"`
	Password string   `json:"password" binding:"required,min=6"`
	Role     UserRole `json:"role"`
}

// TokenResponse represents a JWT token response
type TokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
	User      *User  `json:"user"`
}
