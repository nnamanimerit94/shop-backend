package middleware

import (
	"net/http"
	"strings"

	"shopbackend/utils"

	"github.com/gin-gonic/gin"
)

// AuthRequired checks for a valid JWT on every protected route and stores
// the user_id and role on the Gin context so handlers can use them.
// This is what stops one buyer from touching another buyer's data —
// handlers must always read user_id from here, never trust a value
// sent in the request body or URL.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or malformed authorization header"})
			return
		}

		tokenString := strings.TrimPrefix(header, "Bearer ")
		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// OwnerOnly must be chained after AuthRequired. It blocks any request
// where the token's role isn't "owner" — this is what protects things
// like editing the payout account number or confirming payments.
func OwnerOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "owner" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "owner access required"})
			return
		}
		c.Next()
	}
}
