package middlewares

import (
	"net/http"
	"strings"

	"santrikoding/backend-api/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// v_jwt_key is the token secret, falling back to "secret_key" when JWT_SECRET is unset.
var v_jwt_key = []byte(config.GetEnv("JWT_SECRET", "secret_key"))

// AuthMiddleware checks the Bearer token and stores the username in the context.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read the Authorization header from the request.
		v_token_string := c.GetHeader("Authorization")

		// Reject requests without a token.
		if v_token_string == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Token is required",
			})
			c.Abort()
			return
		}

		// The header has the form "Bearer <token>".
		v_token_string = strings.TrimPrefix(v_token_string, "Bearer ")

		// Hold the token claims.
		v_claims := &jwt.RegisteredClaims{}

		// Parse the token and verify its signature with v_jwt_key.
		v_token, v_err := jwt.ParseWithClaims(v_token_string, v_claims, func(p_token *jwt.Token) (interface{}, error) {
			// Return the secret used to verify the token.
			return v_jwt_key, nil
		})

		// Reject a token that failed parsing or verification.
		if v_err != nil || !v_token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token",
			})
			c.Abort()
			return
		}

		// Save the "sub" claim so handlers can read it.
		c.Set("username", v_claims.Subject)

		// Continue to the next handler.
		c.Next()
	}
}
