package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/shipment-tracker/service/internal/models"
)

// PostgresRepository handles database operations
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new PostgreSQL repository
func NewPostgresRepository(dsn string, maxOpenConns, maxIdleConns int) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresRepository{db: db}, nil
}

// Close closes the database connection
func (r *PostgresRepository) Close() error {
	return r.db.Close()
}

// User operations

// CreateUser creates a new user
func (r *PostgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	user.ID = uuid.New().String()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	query := `
		INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.Username, user.Email, user.PasswordHash, user.Role,
		user.CreatedAt, user.UpdatedAt,
	)
	return err
}

// GetUserByUsername retrieves a user by username
func (r *PostgresRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, role, created_at, updated_at
		FROM users
		WHERE username = $1
	`
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// GetUserByID retrieves a user by ID
func (r *PostgresRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Shipment operations

// CreateShipment creates a new shipment
func (r *PostgresRepository) CreateShipment(ctx context.Context, shipment *models.Shipment) error {
	shipment.ID = uuid.New().String()
	shipment.CreatedAt = time.Now()
	shipment.UpdatedAt = time.Now()

	query := `
		INSERT INTO shipments (
			id, tracking_number, courier_id, status,
			current_location_lat, current_location_lon, current_location_address,
			current_location_city, current_location_country,
			notes, estimated_delivery_hours, anomaly_flag, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err := r.db.ExecContext(ctx, query,
		shipment.ID, shipment.TrackingNumber, shipment.CourierID, shipment.Status,
		shipment.CurrentLocationLat, shipment.CurrentLocationLon, shipment.CurrentLocationAddress,
		shipment.CurrentLocationCity, shipment.CurrentLocationCountry,
		shipment.Notes, shipment.EstimatedDeliveryHours, shipment.AnomalyFlag, shipment.CreatedAt, shipment.UpdatedAt,
	)
	return err
}

// UpdateShipment updates an existing shipment
func (r *PostgresRepository) UpdateShipment(ctx context.Context, shipment *models.Shipment) error {
	query := `
		UPDATE shipments SET
			status = $2,
			current_location_lat = $3,
			current_location_lon = $4,
			current_location_address = $5,
			current_location_city = $6,
			current_location_country = $7,
			notes = $8,
			estimated_delivery_hours = $9,
			anomaly_flag = $10,
			updated_at = $11
		WHERE tracking_number = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		shipment.TrackingNumber, shipment.Status,
		shipment.CurrentLocationLat, shipment.CurrentLocationLon, shipment.CurrentLocationAddress,
		shipment.CurrentLocationCity, shipment.CurrentLocationCountry,
		shipment.Notes, shipment.EstimatedDeliveryHours, shipment.AnomalyFlag, time.Now(),
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// GetShipmentByTrackingNumber retrieves a shipment by tracking number
func (r *PostgresRepository) GetShipmentByTrackingNumber(ctx context.Context, trackingNumber string) (*models.Shipment, error) {
	shipment := &models.Shipment{}
	query := `
		SELECT id, tracking_number, courier_id, status,
			current_location_lat, current_location_lon, current_location_address,
			current_location_city, current_location_country,
			notes, estimated_delivery_hours, anomaly_flag, created_at, updated_at
		FROM shipments
		WHERE tracking_number = $1
	`
	err := r.db.QueryRowContext(ctx, query, trackingNumber).Scan(
		&shipment.ID, &shipment.TrackingNumber, &shipment.CourierID, &shipment.Status,
		&shipment.CurrentLocationLat, &shipment.CurrentLocationLon, &shipment.CurrentLocationAddress,
		&shipment.CurrentLocationCity, &shipment.CurrentLocationCountry,
		&shipment.Notes, &shipment.EstimatedDeliveryHours, &shipment.AnomalyFlag, &shipment.CreatedAt, &shipment.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return shipment, nil
}

// ListShipments retrieves shipments with pagination
func (r *PostgresRepository) ListShipments(ctx context.Context, limit, offset int) ([]*models.Shipment, error) {
	query := `
		SELECT id, tracking_number, courier_id, status,
			current_location_lat, current_location_lon, current_location_address,
			current_location_city, current_location_country,
			notes, estimated_delivery_hours, anomaly_flag, created_at, updated_at
		FROM shipments
		ORDER BY updated_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shipments []*models.Shipment
	for rows.Next() {
		shipment := &models.Shipment{}
		err := rows.Scan(
			&shipment.ID, &shipment.TrackingNumber, &shipment.CourierID, &shipment.Status,
			&shipment.CurrentLocationLat, &shipment.CurrentLocationLon, &shipment.CurrentLocationAddress,
			&shipment.CurrentLocationCity, &shipment.CurrentLocationCountry,
			&shipment.Notes, &shipment.EstimatedDeliveryHours, &shipment.AnomalyFlag, &shipment.CreatedAt, &shipment.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		shipments = append(shipments, shipment)
	}
	return shipments, rows.Err()
}

// CreateShipmentHistory creates a history record
func (r *PostgresRepository) CreateShipmentHistory(ctx context.Context, history *models.ShipmentHistory) error {
	history.ID = uuid.New().String()
	if history.Timestamp.IsZero() {
		history.Timestamp = time.Now()
	}

	query := `
		INSERT INTO shipment_history (
			id, shipment_id, tracking_number, status,
			location_lat, location_lon, location_address,
			location_city, location_country,
			notes, estimated_delivery_hours, timestamp
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.ExecContext(ctx, query,
		history.ID, history.ShipmentID, history.TrackingNumber, history.Status,
		history.LocationLat, history.LocationLon, history.LocationAddress,
		history.LocationCity, history.LocationCountry,
		history.Notes, history.EstimatedDeliveryHours, history.Timestamp,
	)
	return err
}

// GetShipmentHistory retrieves history for a shipment
func (r *PostgresRepository) GetShipmentHistory(ctx context.Context, trackingNumber string) ([]*models.ShipmentHistory, error) {
	query := `
		SELECT id, shipment_id, tracking_number, status,
			location_lat, location_lon, location_address,
			location_city, location_country,
			notes, estimated_delivery_hours, timestamp
		FROM shipment_history
		WHERE tracking_number = $1
		ORDER BY timestamp DESC
	`
	rows, err := r.db.QueryContext(ctx, query, trackingNumber)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []*models.ShipmentHistory
	for rows.Next() {
		h := &models.ShipmentHistory{}
		err := rows.Scan(
			&h.ID, &h.ShipmentID, &h.TrackingNumber, &h.Status,
			&h.LocationLat, &h.LocationLon, &h.LocationAddress,
			&h.LocationCity, &h.LocationCountry,
			&h.Notes, &h.EstimatedDeliveryHours, &h.Timestamp,
		)
		if err != nil {
			return nil, err
		}
		history = append(history, h)
	}
	return history, rows.Err()
}

// GetStaleShipments retrieves shipments that haven't been updated in the specified duration
func (r *PostgresRepository) GetStaleShipments(ctx context.Context, duration time.Duration) ([]*models.Shipment, error) {
	query := `
		SELECT id, tracking_number, courier_id, status,
			current_location_lat, current_location_lon, current_location_address,
			current_location_city, current_location_country,
			notes, estimated_delivery_hours, anomaly_flag, created_at, updated_at
		FROM shipments
		WHERE updated_at < $1
			AND status NOT IN ('DELIVERED', 'FAILED', 'RETURNED')
			AND anomaly_flag = FALSE
		ORDER BY updated_at ASC
	`
	threshold := time.Now().Add(-duration)
	rows, err := r.db.QueryContext(ctx, query, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shipments []*models.Shipment
	for rows.Next() {
		shipment := &models.Shipment{}
		err := rows.Scan(
			&shipment.ID, &shipment.TrackingNumber, &shipment.CourierID, &shipment.Status,
			&shipment.CurrentLocationLat, &shipment.CurrentLocationLon, &shipment.CurrentLocationAddress,
			&shipment.CurrentLocationCity, &shipment.CurrentLocationCountry,
			&shipment.Notes, &shipment.EstimatedDeliveryHours, &shipment.AnomalyFlag, &shipment.CreatedAt, &shipment.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		shipments = append(shipments, shipment)
	}
	return shipments, rows.Err()
}

// MarkShipmentAsAnomaly marks a shipment as having an anomaly
func (r *PostgresRepository) MarkShipmentAsAnomaly(ctx context.Context, trackingNumber string) error {
	query := `UPDATE shipments SET anomaly_flag = TRUE WHERE tracking_number = $1`
	result, err := r.db.ExecContext(ctx, query, trackingNumber)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
