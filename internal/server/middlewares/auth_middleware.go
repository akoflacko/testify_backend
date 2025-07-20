package middlewares

import (
	"log"
	"server/internal/apperrors"
	"server/internal/models"
	"server/internal/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Auth(jwt *utils.JWT, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			AbortWithError(c, apperrors.NewUnauthorizedError("Authorization header is required"))
			return
		}

		tokenString, err := extractBearerToken(authHeader)
		if err != nil {
			AbortWithError(c, err)
			return
		}

		claims, err := jwt.ValidateAccessToken(tokenString)
		if err != nil {
			switch err.Error() {
			case utils.ErrTokenExpired.Error():
				AbortWithError(c, apperrors.New("token_expired", "Your session has expired", 401, err))
			case utils.ErrTokenInvalid.Error(), utils.ErrTokenMalformed.Error(), utils.ErrTokenSignatureInvalid.Error():
				AbortWithError(c, apperrors.NewUnauthorizedError("Invalid token"))
			default:
				AbortWithError(c, apperrors.NewUnauthorizedError("Authentication failed"))
			}
			return
		}

		var user models.User
		if err := db.First(&user, "id = ?", claims.UserID).Error; err != nil {
			AbortWithError(c, apperrors.NewUnauthorizedError("User not found"))
			return
		}

		c.Set("user", &user)

		if elapsed := time.Since(start); elapsed > 20*time.Millisecond {
			log.Printf("Slow auth middleware execution: %s", elapsed)
		}

		c.Next()
	}
}

func extractBearerToken(authHeader string) (string, error) {
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", apperrors.NewBadRequestError("Authorization header format must be Bearer {token}", nil)
	}
	return parts[1], nil
}
