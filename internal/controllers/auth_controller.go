package controllers

import (
	"net/http"
	"server/internal/apperrors"
	"server/internal/dtos"
	"server/internal/server/middlewares"
	"server/internal/services"

	"github.com/gin-gonic/gin"
)

type AuthController interface {
	SignInWithUsernameAndPassword(c *gin.Context)
	SignUp(c *gin.Context)
	RequestOTP(c *gin.Context)
	VerifyOTP(c *gin.Context)
	ResetPassword(c *gin.Context)
	RefreshToken(c *gin.Context)
}

func BindHandler[T any](c *gin.Context) (*T, error) {
	var dto T
	if err := c.ShouldBindJSON(&dto); err != nil {
		return nil, apperrors.NewBadRequestError("Invalid request", err)
	}
	return &dto, nil
}

type authController struct {
	authService services.AuthService
}

func NewAuthController(authService services.AuthService) AuthController {
	return &authController{authService: authService}
}

func (a *authController) SignInWithUsernameAndPassword(c *gin.Context) {
	request, err := BindHandler[dtos.SignInWithUsernameAndPasswordRequestDTO](c)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	response, err := a.authService.SignInWithPhone(request)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (a *authController) SignUp(c *gin.Context) {
	request, err := BindHandler[dtos.SignUpRequestDTO](c)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	response, err := a.authService.SignUp(request)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (a *authController) RefreshToken(c *gin.Context) {
	accessToken := c.GetHeader("Authorization")

	// Remove "Bearer " prefix if present
	if len(accessToken) > 7 && accessToken[:7] == "Bearer " {
		accessToken = accessToken[7:]
	}

	if accessToken == "" {
		middlewares.AbortWithError(c, apperrors.NewUnauthorizedError("Missing access token"))
		return
	}

	response, err := a.authService.RefreshToken(accessToken)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (a *authController) VerifyOTP(c *gin.Context) {
	request, err := BindHandler[dtos.VerifyOTPRequestDTO](c)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	response, err := a.authService.VerifyOTP(request)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (a *authController) RequestOTP(c *gin.Context) {
	request, err := BindHandler[dtos.RequestOTPRequestDTO](c)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	if err := a.authService.RequestOTP(request); err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "OTP request successful"})
}

func (a *authController) ResetPassword(c *gin.Context) {
	request, err := BindHandler[dtos.ResetPasswordRequestDTO](c)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	response, err := a.authService.ResetPassword(request)
	if err != nil {
		middlewares.AbortWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}
