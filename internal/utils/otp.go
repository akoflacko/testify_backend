package utils

import "math/rand"

func GenerateOTP() string {
	// generate a random 6-digit OTP
	otp := make([]byte, 6)
	for i := 0; i < 6; i++ {
		otp[i] = '0' + byte(i%10)
	}

	// shuffle the OTP
	for i := len(otp) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		otp[i], otp[j] = otp[j], otp[i]
	}

	return string(otp)
}
