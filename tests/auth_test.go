package tests

import (
	"testing"
	"time"

	"github.com/shipment-tracker/service/internal/auth"
	"github.com/shipment-tracker/service/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	password := "testpassword123"
	hash, err := auth.HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)
}

func TestCheckPasswordHash(t *testing.T) {
	password := "testpassword123"
	hash, err := auth.HashPassword(password)
	assert.NoError(t, err)

	// Valid password
	assert.True(t, auth.CheckPasswordHash(password, hash))

	// Invalid password
	assert.False(t, auth.CheckPasswordHash("wrongpassword", hash))
}

func TestGenerateToken(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret-key", 24*time.Hour, "test-issuer")

	user := &models.User{
		ID:       "user-123",
		Username: "testuser",
		Email:    "test@example.com",
		Role:     models.RoleCustomer,
	}

	token, expiresAt, err := jwtService.GenerateToken(user)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Greater(t, expiresAt, time.Now().Unix())
}

func TestValidateToken(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret-key", 24*time.Hour, "test-issuer")

	user := &models.User{
		ID:       "user-123",
		Username: "testuser",
		Email:    "test@example.com",
		Role:     models.RoleCustomer,
	}

	token, _, err := jwtService.GenerateToken(user)
	assert.NoError(t, err)

	// Validate valid token
	claims, err := jwtService.ValidateToken(token)
	assert.NoError(t, err)
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, user.Username, claims.Username)
	assert.Equal(t, user.Role, claims.Role)

	// Validate invalid token
	_, err = jwtService.ValidateToken("invalid-token")
	assert.Error(t, err)
}

func TestExpiredToken(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret-key", -1*time.Hour, "test-issuer")

	user := &models.User{
		ID:       "user-123",
		Username: "testuser",
		Email:    "test@example.com",
		Role:     models.RoleCustomer,
	}

	token, _, err := jwtService.GenerateToken(user)
	assert.NoError(t, err)

	// Token should be expired
	_, err = jwtService.ValidateToken(token)
	assert.Error(t, err)
	assert.Equal(t, auth.ErrExpiredToken, err)
}
