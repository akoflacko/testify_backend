package dtos

import "server/internal/constants"

// =================================
// ========== COMMON ===============
// =================================

type UserResponseDTO struct {
	ID          uint    `json:"id"`
	Username    string  `json:"username"`
	Phone       string  `json:"phone"`
	ConfirmedAt *string `json:"confirmed_at,omitempty"`
}

type TokenResponseDTO struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// =================================
// ========== SIGN UP ==============
// =================================

type SignUpRequestDTO struct {
	Username string `json:"username" binding:"required"`
	Phone    string `json:"phone" binding:"required,e164"`
	Password string `json:"password" binding:"required,min=8"`
}

type SignUpResponseDTO struct {
	UserID uint `json:"user_id"`
}

// =================================
// ========== SIGN IN ==============
// =================================

type SignInWithUsernameAndPasswordRequestDTO struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
}

type SignInResponseDTO struct {
	User  UserResponseDTO  `json:"user"`
	Token TokenResponseDTO `json:"token"`
}

// ==========================================
// ========== REQUEST CODE (OTP) ============
// ==========================================

type RequestOTPRequestDTO struct {
	Phone   string               `json:"phone" binding:"required,e164"`
	Purpose constants.OTPPurpose `json:"purpose" binding:"required,oneof=signup login reset_password change_phone"`
}

// ==========================================
// ========== VERIFY OTP ============
// ==========================================

type VerifyOTPRequestDTO struct {
	Phone   string               `json:"phone" binding:"required,e164"`
	Code    string               `json:"code" binding:"required,len=6,numeric"`
	Purpose constants.OTPPurpose `json:"purpose" binding:"required,oneof=signup login reset_password change_phone"`
}

type VerifyOTPResponseDTO struct {
	User       UserResponseDTO  `json:"user"`                  // for signup/login
	Token      TokenResponseDTO `json:"token"`                 // for signup/login
	ResetToken string           `json:"reset_token,omitempty"` // for reset password
}

// =============================================
// ========== RESET PASSWORD ===================
// =============================================

type ResetPasswordRequestDTO struct {
	ResetToken  string `json:"reset_token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

type ResetPasswordResponseDTO struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// =============================================
// ========== CHANGE PHONE =====================
// =============================================

type ChangePhoneRequestDTO struct {
	NewPhone string `json:"new_phone" binding:"required,e164"`
}

type ChangePhoneResponseDTO struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
