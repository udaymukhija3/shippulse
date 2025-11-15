package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/shipment-tracker/service/internal/models"
)

// RedisCache handles caching operations
type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRedisCache creates a new Redis cache
func NewRedisCache(addr, password string, db int, ttl time.Duration) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisCache{
		client: client,
		ttl:    ttl,
	}, nil
}

// Close closes the Redis connection
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// GetShipment retrieves a shipment from cache
func (c *RedisCache) GetShipment(ctx context.Context, trackingNumber string) (*models.Shipment, error) {
	key := fmt.Sprintf("shipment:%s", trackingNumber)
	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var shipment models.Shipment
	if err := json.Unmarshal(data, &shipment); err != nil {
		return nil, err
	}
	return &shipment, nil
}

// SetShipment stores a shipment in cache
func (c *RedisCache) SetShipment(ctx context.Context, shipment *models.Shipment) error {
	key := fmt.Sprintf("shipment:%s", shipment.TrackingNumber)
	data, err := json.Marshal(shipment)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

// DeleteShipment removes a shipment from cache
func (c *RedisCache) DeleteShipment(ctx context.Context, trackingNumber string) error {
	key := fmt.Sprintf("shipment:%s", trackingNumber)
	return c.client.Del(ctx, key).Err()
}

// PublishShipmentUpdate publishes a shipment update to subscribers
func (c *RedisCache) PublishShipmentUpdate(ctx context.Context, shipment *models.Shipment) error {
	data, err := json.Marshal(shipment)
	if err != nil {
		return err
	}
	return c.client.Publish(ctx, "shipment:updates", data).Err()
}

// SubscribeToShipmentUpdates subscribes to shipment updates
func (c *RedisCache) SubscribeToShipmentUpdates(ctx context.Context) *redis.PubSub {
	return c.client.Subscribe(ctx, "shipment:updates")
}

// GetActiveShipmentCount returns the count of active shipments
func (c *RedisCache) GetActiveShipmentCount(ctx context.Context) (int64, error) {
	count, err := c.client.DBSize(ctx).Result()
	if err != nil {
		return 0, err
	}
	return count, nil
}
