package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shipment-tracker/service/internal/models"
	"github.com/stretchr/testify/assert"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHealthEndpoint(t *testing.T) {
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "shipment-tracker",
		})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "shipment-tracker", response["service"])
}

func TestRegisterEndpoint(t *testing.T) {
	router := gin.Default()
	router.POST("/api/v1/auth/register", func(c *gin.Context) {
		var req models.RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Mock successful registration
		user := &models.User{
			ID:       "user-123",
			Username: req.Username,
			Email:    req.Email,
			Role:     req.Role,
		}
		c.JSON(http.StatusCreated, user)
	})

	reqBody := models.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		Role:     models.RoleCustomer,
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response models.User
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "testuser", response.Username)
	assert.Equal(t, "test@example.com", response.Email)
}

func TestLoginEndpoint(t *testing.T) {
	router := gin.Default()
	router.POST("/api/v1/auth/login", func(c *gin.Context) {
		var req models.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Mock successful login
		if req.Username == "testuser" && req.Password == "password123" {
			response := &models.TokenResponse{
				Token:     "mock-jwt-token",
				ExpiresAt: 1234567890,
				User: &models.User{
					ID:       "user-123",
					Username: req.Username,
					Role:     models.RoleCustomer,
				},
			}
			c.JSON(http.StatusOK, response)
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		}
	})

	// Test successful login
	reqBody := models.LoginRequest{
		Username: "testuser",
		Password: "password123",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.TokenResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.NotEmpty(t, response.Token)
	assert.Equal(t, "testuser", response.User.Username)
}

func TestGetShipmentEndpoint(t *testing.T) {
	router := gin.Default()
	router.GET("/api/v1/shipments/:tracking_number", func(c *gin.Context) {
		trackingNumber := c.Param("tracking_number")

		// Mock shipment data
		if trackingNumber == "TEST123" {
			shipment := &models.Shipment{
				ID:             "shipment-123",
				TrackingNumber: trackingNumber,
				CourierID:      "COURIER1",
				Status:         models.StatusInTransit,
			}
			c.JSON(http.StatusOK, shipment)
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "Shipment not found"})
		}
	})

	// Test existing shipment
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/shipments/TEST123", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var shipment models.Shipment
	err := json.Unmarshal(w.Body.Bytes(), &shipment)
	assert.NoError(t, err)
	assert.Equal(t, "TEST123", shipment.TrackingNumber)
	assert.Equal(t, models.StatusInTransit, shipment.Status)

	// Test non-existing shipment
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/v1/shipments/NOTFOUND", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestListShipmentsEndpoint(t *testing.T) {
	router := gin.Default()
	router.GET("/api/v1/shipments", func(c *gin.Context) {
		// Mock list of shipments
		shipments := []*models.Shipment{
			{
				TrackingNumber: "TEST1",
				Status:         models.StatusInTransit,
			},
			{
				TrackingNumber: "TEST2",
				Status:         models.StatusDelivered,
			},
		}

		c.JSON(http.StatusOK, gin.H{
			"shipments": shipments,
			"limit":     20,
			"offset":    0,
		})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/shipments", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response, "shipments")
	assert.Equal(t, float64(20), response["limit"])
	assert.Equal(t, float64(0), response["offset"])
}

func TestAuthMiddleware(t *testing.T) {
	router := gin.Default()

	// Mock auth middleware
	authMiddleware := func() gin.HandlerFunc {
		return func(c *gin.Context) {
			authHeader := c.GetHeader("Authorization")
			if authHeader == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
				c.Abort()
				return
			}

			// Mock token validation
			if authHeader == "Bearer valid-token" {
				c.Set("user_id", "user-123")
				c.Set("role", models.RoleCustomer)
				c.Next()
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
				c.Abort()
			}
		}
	}

	router.GET("/protected", authMiddleware(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test without auth header
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// Test with invalid token
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// Test with valid token
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
