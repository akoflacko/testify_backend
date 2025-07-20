package middlewares

import (
	"errors"
	"server/internal/apperrors"

	"github.com/gin-gonic/gin"
)

func AbortWithError(c *gin.Context, err error) {
	if err == nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "An unexpected error occurred",
		})
		return
	}

	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		resp := gin.H{
			"code":    appErr.Code,
			"message": appErr.Message,
		}

		if appErr.Err != nil {
			resp["details"] = appErr.Err.Error()
		}

		c.AbortWithStatusJSON(appErr.HTTPStatus, resp)
		return
	}

	// Оборачиваем как 400 Bad Request, если не AppError
	badRequestErr := apperrors.NewBadRequestError("An unexpected error occurred", err)
	c.AbortWithStatusJSON(badRequestErr.HTTPStatus, gin.H{
		"code":    badRequestErr.Code,
		"message": badRequestErr.Message,
		"details": err.Error(),
	})
}
