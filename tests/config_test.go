package tests

import (
	"os"
	"testing"
	"time"

	"github.com/shipment-tracker/service/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestLoadDefaultConfig(t *testing.T) {
	cfg := config.Load()

	assert.NotNil(t, cfg)
	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, "8080", cfg.Server.Port)
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, "5432", cfg.Database.Port)
	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, "6379", cfg.Redis.Port)
	assert.Equal(t, "9090", cfg.GRPC.Port)
	assert.Equal(t, "9091", cfg.Prometheus.Port)
	assert.Equal(t, "/metrics", cfg.Prometheus.Path)
}

func TestLoadConfigFromEnv(t *testing.T) {
	os.Setenv("SERVER_PORT", "3000")
	os.Setenv("DB_HOST", "postgres")
	os.Setenv("REDIS_HOST", "redis")
	defer func() {
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("DB_HOST")
		os.Unsetenv("REDIS_HOST")
	}()

	cfg := config.Load()

	assert.Equal(t, "3000", cfg.Server.Port)
	assert.Equal(t, "postgres", cfg.Database.Host)
	assert.Equal(t, "redis", cfg.Redis.Host)
}

func TestDatabaseDSN(t *testing.T) {
	cfg := &config.DatabaseConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "testuser",
		Password: "testpass",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	dsn := cfg.GetDSN()
	expected := "host=localhost port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	assert.Equal(t, expected, dsn)
}

func TestRedisAddr(t *testing.T) {
	cfg := &config.RedisConfig{
		Host: "localhost",
		Port: "6379",
	}

	addr := cfg.GetRedisAddr()
	assert.Equal(t, "localhost:6379", addr)
}

func TestJWTConfig(t *testing.T) {
	cfg := config.Load()
	assert.NotEmpty(t, cfg.JWT.SecretKey)
	assert.Equal(t, 24*time.Hour, cfg.JWT.ExpirationTime)
}
