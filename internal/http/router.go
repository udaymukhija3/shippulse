package http

import (
	"github.com/gin-gonic/gin"
	"github.com/shipment-tracker/service/internal/auth"
	"github.com/shipment-tracker/service/internal/models"
	"github.com/shipment-tracker/service/internal/websocket"
)

// SetupRouter configures all HTTP routes
func SetupRouter(handler *Handler, jwtService *auth.JWTService, wsHub *websocket.Hub) *gin.Engine {
	router := gin.Default()

	// Middleware
	router.Use(CORSMiddleware())

	// Health check
	router.GET("/health", handler.Health)

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handler.Register)
			auth.POST("/login", handler.Login)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(AuthMiddleware(jwtService))
		{
			// User routes
			protected.GET("/profile", handler.GetProfile)

			// Shipment routes (all authenticated users can view)
			shipments := protected.Group("/shipments")
			{
				shipments.GET("", handler.ListShipments)
				shipments.GET("/:tracking_number", handler.GetShipment)
				shipments.GET("/:tracking_number/history", handler.GetShipmentHistory)

				// Admin and courier only routes
				adminCourier := shipments.Group("")
				adminCourier.Use(RoleMiddleware(models.RoleAdmin, models.RoleCourier))
				{
					adminCourier.POST("", handler.CreateShipment)
					adminCourier.PUT("/:tracking_number", handler.UpdateShipment)
				}
			}
		}

		// WebSocket endpoint (requires authentication via query param)
		v1.GET("/ws", func(c *gin.Context) {
			token := c.Query("token")
			if token == "" {
				c.JSON(401, gin.H{"error": "Token required"})
				return
			}

			claims, err := jwtService.ValidateToken(token)
			if err != nil {
				c.JSON(401, gin.H{"error": "Invalid token"})
				return
			}

			websocket.ServeWs(wsHub, c.Writer, c.Request, claims.UserID)
		})
	}

	return router
}
