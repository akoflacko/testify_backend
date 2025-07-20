// internal/middlewares/context.go
package middlewares

import (
	"server/internal/apperrors"
	"server/internal/models"

	"github.com/gin-gonic/gin"
)

func GetUser(c *gin.Context) (*models.User, error) {
	userAny, exists := c.Get("user")
	if !exists {
		return nil, apperrors.NewUnauthorizedError("User context not found")
	}

	user, ok := userAny.(*models.User)
	if !ok || user == nil {
		return nil, apperrors.NewUnauthorizedError("Invalid user context")
	}

	return user, nil
}
