package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	pkgjwt "sneakfeet/pkg/jwt"
	"sneakfeet/pkg/response"
)

// AuthMiddleware returns a Gin middleware that validates JWT Bearer tokens.
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse(
				response.ErrAuthUnauthorized,
				"Authorization header is required",
			))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse(
				response.ErrAuthUnauthorized,
				"Invalid authorization header format",
			))
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := pkgjwt.ParseToken(tokenString, jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, response.ErrorResponse(
				response.ErrAuthUnauthorized,
				"Invalid or expired token",
			))
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)
		c.Next()
	}
}
