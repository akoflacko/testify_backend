package apperrors

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	Code       string // Код ошибки, например "user_already_exists"
	Message    string // Сообщение пользователю
	Err        error  // Оригинальная ошибка (опционально)
	HTTPStatus int    // HTTP статус-код
}

func (e AppError) Error() string {
	return e.Message
}

func (e AppError) Unwrap() error {
	return e.Err
}

func Is(err error, code string) bool {
	var appErr AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}

func GetHTTPStatus(err error) int {
	var appErr AppError
	if errors.As(err, &appErr) {
		return appErr.HTTPStatus
	}
	return http.StatusInternalServerError
}

func (e AppError) GetErrorResponse() map[string]interface{} {
	return map[string]interface{}{
		"code":    e.Code,
		"status":  e.HTTPStatus,
		"message": e.Message,
	}
}

const (
	UserAlreadyExists  = "user_already_exists"
	UserNotFound       = "user_not_found"
	InvalidCredentials = "invalid_credentials"
	BadRequest         = "bad_request"
	ServerError        = "server_error"
	Unauthorized       = "unauthorized"
	Forbidden          = "forbidden"
	NotFound           = "not_found"
	TokenExpired       = "token_expired"
	TokenRevoked       = "token_revoked"
	InvalidOTP         = "invalid_otp"
)

func New(code string, message string, httpStatus int, originalErr error) AppError {
	return AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
		Err:        originalErr,
	}
}

func NewUserAlreadyExistsError() AppError {
	return AppError{
		Code:       UserAlreadyExists,
		Message:    "User already exists",
		HTTPStatus: http.StatusConflict,
	}
}

func NewUserNotFoundError() AppError {
	return AppError{
		Code:       UserNotFound,
		Message:    "User not found",
		HTTPStatus: http.StatusNotFound,
	}
}

func NewInvalidCredentialsError() AppError {
	return AppError{
		Code:       InvalidCredentials,
		Message:    "Invalid credentials",
		HTTPStatus: http.StatusUnauthorized,
	}
}

func NewBadRequestError(message string, originalErr error) AppError {
	if message == "" {
		message = "Invalid request"
	}
	return AppError{
		Code:       BadRequest,
		Message:    message,
		HTTPStatus: http.StatusBadRequest,
		Err:        originalErr,
	}
}

func NewServerError(message string, originalErr error) AppError {
	if message == "" {
		message = "Internal server error"
	}

	var formattedMessage string
	if originalErr != nil {
		formattedMessage = fmt.Sprintf("%s: %v", message, originalErr)
	} else {
		formattedMessage = message
	}

	return AppError{
		Code:       ServerError,
		Message:    formattedMessage,
		HTTPStatus: http.StatusInternalServerError,
		Err:        originalErr,
	}
}

func NewUnauthorizedError(message string) AppError {
	if message == "" {
		message = "Unauthorized"
	}
	return AppError{
		Code:       Unauthorized,
		Message:    message,
		HTTPStatus: http.StatusUnauthorized,
	}
}

func NewForbiddenError(message string) AppError {
	if message == "" {
		message = "Forbidden"
	}
	return AppError{
		Code:       Forbidden,
		Message:    message,
		HTTPStatus: http.StatusForbidden,
	}
}

func NewNotFoundError(message string) AppError {
	if message == "" {
		message = "Not found"
	}
	return AppError{
		Code:       NotFound,
		Message:    message,
		HTTPStatus: http.StatusNotFound,
	}
}

func NewConflictError(message string) AppError {
	if message == "" {
		message = "Conflict"
	}
	return AppError{
		Code:       "conflict",
		Message:    message,
		HTTPStatus: http.StatusConflict,
	}
}

func NewTokenExpiredError() AppError {
	return AppError{
		Code:       TokenExpired,
		Message:    "Token expired",
		HTTPStatus: http.StatusUnauthorized,
	}
}

func NewTokenRevokedError() AppError {
	return AppError{
		Code:       TokenRevoked,
		Message:    "Token revoked",
		HTTPStatus: http.StatusUnauthorized,
	}
}

func NewInvalidOTPError() AppError {
	return AppError{
		Code:       InvalidOTP,
		Message:    "Invalid or expired OTP",
		HTTPStatus: http.StatusBadRequest,
	}
}
