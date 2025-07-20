package services

import (
	"errors"
	"log"
	"server/internal/apperrors"
	"server/internal/config"
	"server/internal/constants"
	"server/internal/dtos"
	"server/internal/models"
	"server/internal/repositories"
	"server/internal/utils"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type AuthService interface {
	SignInWithPhone(request *dtos.SignInWithUsernameAndPasswordRequestDTO) (*dtos.SignInResponseDTO, error)
	SignUp(request *dtos.SignUpRequestDTO) (*dtos.SignUpResponseDTO, error)
	RequestOTP(request *dtos.RequestOTPRequestDTO) error
	VerifyOTP(request *dtos.VerifyOTPRequestDTO) (*dtos.VerifyOTPResponseDTO, error)
	RefreshToken(string) (*dtos.TokenResponseDTO, error)
	CheckUsernameAvailability(username string) (bool, error)
	ResetPassword(request *dtos.ResetPasswordRequestDTO) (*dtos.ResetPasswordResponseDTO, error)
}

type authService struct {
	cfg *config.Config
	jwt *utils.JWT

	userRepo               repositories.UsersRepository
	otpRepo                repositories.OtpRepository
	resetPasswordTokenRepo repositories.ResetPasswordTokenRepository

	smsService SmsService
}

func NewAuthService(userRepo repositories.UsersRepository, otpRepo repositories.OtpRepository, resetPasswordTokenRepo repositories.ResetPasswordTokenRepository,
	smsService SmsService, jwt *utils.JWT, cfg *config.Config) AuthService {
	return &authService{
		userRepo:               userRepo,
		otpRepo:                otpRepo,
		resetPasswordTokenRepo: resetPasswordTokenRepo,
		smsService:             smsService,
		jwt:                    jwt,
		cfg:                    cfg,
	}
}

func (s *authService) SignInWithPhone(request *dtos.SignInWithUsernameAndPasswordRequestDTO) (*dtos.SignInResponseDTO, error) {
	if request.Username == "" || request.Password == "" {
		return nil, apperrors.NewBadRequestError("phone and password are required", nil)
	}

	user, err := s.userRepo.GetByUsername(request.Username)
	if err != nil {
		return nil, apperrors.NewServerError("error getting user by phone: %v", err)
	}

	if user == nil {
		return nil, apperrors.NewUserNotFoundError()
	}

	if !utils.CheckPasswordHash(request.Password, user.PasswordHash) {
		return nil, apperrors.NewInvalidCredentialsError()
	}

	accessToken, refreshToken, error := s.jwt.GenerateTokenPair(strconv.Itoa(int(user.ID)), "", nil)
	if error != nil {
		return nil, apperrors.NewServerError("error generating token pair: %v", error)
	}

	response := &dtos.SignInResponseDTO{
		User: dtos.UserResponseDTO{
			ID:       user.ID,
			Username: user.Username,
			Phone:    user.Phone,
		},
		Token: dtos.TokenResponseDTO{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}

	return response, nil
}

func (s *authService) SignUp(request *dtos.SignUpRequestDTO) (*dtos.SignUpResponseDTO, error) {
	existingUser, err := s.userRepo.GetByPhoneOrUsername(request.Username, request.Phone)
	if err != nil {
		return nil, apperrors.NewServerError("error checking sign up availability: %v", err)
	}

	if existingUser != nil {
		if existingUser.ConfirmedAt != nil {
			return nil, apperrors.NewUserAlreadyExistsError()
		}
	}

	// Hash the password
	hash, err := utils.HashPassword(request.Password)
	if err != nil {
		return nil, err
	}

	// Create a new user
	user := &models.User{
		Phone:        request.Phone,
		Username:     request.Username,
		PasswordHash: hash,
	}

	err = s.userRepo.Upsert(user)
	if err != nil {
		return nil, apperrors.NewServerError("error creating user: %v", err)
	}

	if err := s.generateAndSendOTP(user, constants.PurposeSignup); err != nil {
		// Log the error but do not return it to avoid exposing sensitive information
		log.Printf("error generating and sending OTP: %v", err)
	}

	return &dtos.SignUpResponseDTO{
		UserID: user.ID,
	}, nil
}

func (s *authService) generateAndSendOTP(user *models.User, purpose constants.OTPPurpose) error {
	// Generate a new OTP code
	isProd := s.cfg.AppEnv == "production" || s.cfg.AppEnv == "prod"

	otpCode := ""

	if isProd {
		// Генерируем OTP-код для продакшн окружения
		otpCode = utils.GenerateOTP()
	} else {
		// Генерируем OTP-код для тестового окружения
		otpCode = "123456" // Фиксированный код для тестирования
	}

	// Создаем запись OTP в базе данных
	otp := &models.OTP{
		UserID:    user.ID,
		Code:      otpCode,
		Purpose:   string(purpose),
		ExpiresAt: time.Now().Add(5 * time.Minute), // Устанавливаем срок действия OTP на 5 минут
	}

	if err := s.otpRepo.Create(otp); err != nil {
		return apperrors.NewServerError("error creating OTP", err)
	}

	// Отправляем OTP-код пользователю
	if isProd {
		if err := s.smsService.SendOTP(user.Phone, otpCode); err != nil {
			return apperrors.NewServerError("error sending OTP", err)
		}
	}

	return nil
}

func (s *authService) RefreshToken(token string) (*dtos.TokenResponseDTO, error) {
	// Используем метод RefreshTokens из JWT-утилиты
	accessToken, refreshToken, err := s.jwt.RefreshTokens(token)
	if err != nil {
		// Преобразуем ошибки JWT в ошибки приложения
		switch {
		case errors.Is(err, utils.ErrTokenExpired):
			return nil, apperrors.NewTokenExpiredError()
		case errors.Is(err, utils.ErrTokenInvalid),
			errors.Is(err, utils.ErrTokenMalformed),
			errors.Is(err, utils.ErrTokenSignatureInvalid):
			return nil, apperrors.NewInvalidCredentialsError()
		case errors.Is(err, utils.ErrTokenRevoked):
			return nil, apperrors.NewTokenRevokedError()
		default:
			return nil, apperrors.NewServerError("error refreshing token", err)
		}
	}

	return &dtos.TokenResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *authService) CheckUsernameAvailability(username string) (bool, error) {
	if username == "" {
		return false, apperrors.NewBadRequestError("username is required", nil)
	}

	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return false, apperrors.NewServerError("error checking username availability", err)
	}

	return user == nil, nil
}

func (s *authService) RequestOTP(request *dtos.RequestOTPRequestDTO) error {
	if request.Phone == "" || request.Purpose == "" {
		return apperrors.NewBadRequestError("phone and purpose are required", nil)
	}

	// Check if the user exists by phone
	user, err := s.userRepo.GetByPhone(request.Phone)
	if err != nil {
		return apperrors.NewServerError("error getting user by phone", err)
	}

	if user == nil {
		return apperrors.NewUserNotFoundError()
	}

	// Generate and send OTP
	if err := s.generateAndSendOTP(user, request.Purpose); err != nil {
		return err
	}

	return nil
}

func (s *authService) VerifyOTP(request *dtos.VerifyOTPRequestDTO) (*dtos.VerifyOTPResponseDTO, error) {
	if request.Phone == "" || request.Code == "" {
		return nil, apperrors.NewBadRequestError("phone and code are required", nil)
	}

	user, err := s.userRepo.GetByPhone(request.Phone)
	if err != nil {
		return nil, apperrors.NewServerError("error getting user by phone", err)
	}

	if user == nil {
		return nil, apperrors.NewUserNotFoundError()
	}

	switch request.Purpose {
	case constants.PurposeSignup:
		return s.confirmUser(user, request.Code)
	case constants.PurposeLogin:
		return s.login(user, request.Code)
	case constants.PurposeResetPassword:
		return s.resetPassword(user, request.Code)
	default:
		return nil, apperrors.NewBadRequestError("unsupported purpose", nil)
	}
}

func (s *authService) confirmUser(user *models.User, otpCode string) (*dtos.VerifyOTPResponseDTO, error) {
	if user.ConfirmedAt != nil {
		return nil, apperrors.NewBadRequestError("user already confirmed", nil)
	}

	otp, err := s.otpRepo.GetByUserAndPurpose(user.ID, string(constants.PurposeSignup))
	if err != nil {
		return nil, apperrors.NewServerError("error getting OTP", err)
	}

	if otp == nil || otp.ExpiresAt.Before(time.Now()) || otp.Code != otpCode || otp.Purpose != string(constants.PurposeSignup) {
		return nil, apperrors.NewInvalidOTPError()
	}

	if err := s.userRepo.Confirm(user); err != nil {
		return nil, apperrors.NewServerError("error confirming user", err)
	}

	if err = s.otpRepo.Delete(otp); err != nil {
		return nil, apperrors.NewServerError("error deleting OTP", err)
	}

	accessToken, refreshToken, err := s.jwt.GenerateTokenPair(strconv.Itoa(int(user.ID)), "", nil)
	if err != nil {
		return nil, apperrors.NewServerError("error generating token pair", err)
	}

	confirmedAt := user.ConfirmedAt.Format(time.RFC3339)
	response := &dtos.VerifyOTPResponseDTO{
		User: dtos.UserResponseDTO{
			ID:          user.ID,
			Username:    user.Username,
			Phone:       user.Phone,
			ConfirmedAt: &confirmedAt,
		},
		Token: dtos.TokenResponseDTO{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}

	return response, nil
}

func (s *authService) login(user *models.User, code string) (*dtos.VerifyOTPResponseDTO, error) {
	if user.ConfirmedAt == nil {
		return nil, apperrors.NewBadRequestError("user not confirmed", nil)
	}

	otp, err := s.otpRepo.GetByUserAndPurpose(user.ID, string(constants.PurposeLogin))
	if err != nil {
		return nil, apperrors.NewServerError("error getting OTP", err)
	}

	if otp == nil || otp.ExpiresAt.Before(time.Now()) || otp.Code != code || otp.Purpose != string(constants.PurposeLogin) {
		return nil, apperrors.NewInvalidOTPError()
	}

	if err = s.otpRepo.Delete(otp); err != nil {
		return nil, apperrors.NewServerError("error deleting OTP", err)
	}

	accessToken, refreshToken, err := s.jwt.GenerateTokenPair(strconv.Itoa(int(user.ID)), "", nil)
	if err != nil {
		return nil, apperrors.NewServerError("error generating token pair", err)
	}

	confirmedAt := user.ConfirmedAt.Format(time.RFC3339)
	response := &dtos.VerifyOTPResponseDTO{
		User: dtos.UserResponseDTO{
			ID:          user.ID,
			Username:    user.Username,
			Phone:       user.Phone,
			ConfirmedAt: &confirmedAt,
		},
		Token: dtos.TokenResponseDTO{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}

	return response, nil
}

func (s *authService) resetPassword(user *models.User, code string) (*dtos.VerifyOTPResponseDTO, error) {
	if user.ConfirmedAt == nil {
		return nil, apperrors.NewBadRequestError("user not confirmed", nil)
	}

	otp, err := s.otpRepo.GetByUserAndPurpose(user.ID, string(constants.PurposeResetPassword))
	if err != nil {
		return nil, apperrors.NewServerError("error getting OTP", err)
	}

	if otp == nil || otp.ExpiresAt.Before(time.Now()) || otp.Code != code || otp.Purpose != string(constants.PurposeResetPassword) {
		return nil, apperrors.NewInvalidOTPError()
	}

	if err = s.otpRepo.Delete(otp); err != nil {
		return nil, apperrors.NewServerError("error deleting OTP", err)
	}

	token := uuid.New().String()

	// Generate a reset password token
	resetToken := &models.ResetPasswordToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour), // Token valid for 24 hours
	}

	if err := s.resetPasswordTokenRepo.Create(resetToken); err != nil {
		return nil, apperrors.NewServerError("error creating reset password token", err)
	}

	return &dtos.VerifyOTPResponseDTO{ResetToken: resetToken.Token}, nil
}

func (s *authService) ResetPassword(request *dtos.ResetPasswordRequestDTO) (*dtos.ResetPasswordResponseDTO, error) {
	if request.ResetToken == "" || request.NewPassword == "" {
		return nil, apperrors.NewBadRequestError("reset token and new password are required", nil)
	}

	resetToken, err := s.resetPasswordTokenRepo.GetByToken(request.ResetToken)
	if err != nil {
		return nil, apperrors.NewServerError("error getting reset password token", err)
	}

	if resetToken == nil || resetToken.ExpiresAt.Before(time.Now()) {
		return nil, apperrors.NewBadRequestError("invalid or expired reset token", nil)
	}

	user, err := s.userRepo.GetByID(resetToken.UserID)
	if err != nil {
		return nil, apperrors.NewServerError("error getting user by ID", err)
	}

	if user == nil {
		return nil, apperrors.NewUserNotFoundError()
	}

	newPasswordHash, err := utils.HashPassword(request.NewPassword)
	if err != nil {
		return nil, apperrors.NewServerError("error hashing new password", err)
	}

	if err := s.userRepo.UpdatePassword(user, newPasswordHash); err != nil {
		return nil, apperrors.NewServerError("error updating user password", err)
	}

	if err := s.resetPasswordTokenRepo.Delete(resetToken); err != nil {
		return nil, apperrors.NewServerError("error deleting reset password token", err)
	}

	return &dtos.ResetPasswordResponseDTO{Message: "password reset successful"}, nil
}
