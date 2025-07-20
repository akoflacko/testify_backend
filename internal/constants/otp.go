package constants

type OTPPurpose string

const (
	PurposeSignup        OTPPurpose = "signup"
	PurposeLogin         OTPPurpose = "login"
	PurposeResetPassword OTPPurpose = "reset_password"
	PurposeChangePhone   OTPPurpose = "change_phone"
)

const OTPCodeTTLSeconds = 5 * 60 // 5 minutes
