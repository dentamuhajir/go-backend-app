package middleware

import (
	"net/http"
	"strings"

	"github.com/dentamuhajir/go-backend-app/internal/service"
	"github.com/gin-gonic/gin"
)

func JWTAUthMiddleware(authService *service.AuthService) gin.HandlerFunc {

	// Middleware function for JWT authentication
	return func(c *gin.Context) {
		// Get Authorization header (should contain "Bearer <token>")
		authHeader := c.GetHeader("Authorization")

		// If no header found, block request
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort() // stop request from continuing
			return
		}

		// Remove "Bearer " prefix to extract the raw token string
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Validate token using your auth service (checks signature, expiry, etc.)
		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			// If validation fails → return 401 Unauthorized
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// Attach user info (from claims) into Gin context
		// so you can access it later in handlers
		// c.Set("user_id", (*claims)["user_id"])
		// c.Set("email", (*claims)["email"])
		// c.Set("role", (*claims)["role"])
		c.Set("user_id", (*claims)["user_id"])
		c.Set("email", (*claims)["email"])
		c.Set("role", (*claims)["role"])

		// Continue to next handler if token is valid
		c.Next()
	}
}
