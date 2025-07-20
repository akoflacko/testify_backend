package server

import (
	"net/http"
	"server/internal/apperrors"
	"server/internal/controllers"
	"server/internal/server/middlewares"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func (s *Server) RegisterRoutes(
	authController controllers.AuthController,
) http.Handler {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Глобальный обработчик ошибок
	router.Use(func(c *gin.Context) {
		c.Next()
		for _, err := range c.Errors {
			if appErr, ok := err.Err.(apperrors.AppError); ok {
				c.AbortWithStatusJSON(appErr.HTTPStatus, appErr.GetErrorResponse())
				return
			}
			// Fallback — обычная 500 ошибка
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
		}
	})

	// Настройка CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://*", "http://*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300 * time.Second,
	}))

	router.GET("/", s.HelloWorldHandler)

	router.GET("/health",
		middlewares.Auth(s.jwt, s.db.GetDB()),
		middlewares.RequireConfirmed(),
		s.healthHandler,
	)

	auth := router.Group("/auth")
	{
		auth.POST("/signin", authController.SignInWithUsernameAndPassword)
		auth.POST("/signup", authController.SignUp)
		auth.POST("/refresh", authController.RefreshToken)
		auth.POST("/verify", authController.VerifyOTP)
		auth.POST("/request-otp", authController.RequestOTP)
		auth.POST("/reset-password", authController.ResetPassword)
	}

	return router
}

func (s *Server) HelloWorldHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Hello World"})
}

func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"db":     s.db.Health(),
		"uptime": time.Since(s.startTime).String(),
	})
}
