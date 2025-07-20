// middlewares/require_confirmed.go
package middlewares

import (
	"server/internal/apperrors"
	"server/internal/models"

	"github.com/gin-gonic/gin"
)

func RequireConfirmed() gin.HandlerFunc {
	return func(c *gin.Context) {
		userAny, exists := c.Get("user")
		if !exists {
			AbortWithError(c, apperrors.NewUnauthorizedError("User context not found"))
			return
		}

		user, ok := userAny.(*models.User)
		if !ok || user == nil {
			AbortWithError(c, apperrors.NewUnauthorizedError("Invalid user context"))
			return
		}

		if user.ConfirmedAt == nil {
			err := apperrors.NewForbiddenError("Please confirm your account to continue")
			AbortWithError(c, err)
			return
		}

		c.Next()
	}
}
