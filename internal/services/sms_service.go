package services

import (
	"fmt"
	"net/http"
	"net/url"

	"server/internal/apperrors"
	"server/internal/config"
)

type SmsService struct {
	cfg *config.Config
}

func NewSmsService(
	cfg *config.Config,
) *SmsService {
	return &SmsService{
		cfg: cfg,
	}
}

func (s *SmsService) SendOTP(phone string, code string) error {
	params := url.Values{}
	params.Set("login", s.cfg.SMS.Login)
	params.Set("psw", s.cfg.SMS.Password)
	params.Set("phones", phone)
	params.Set("mes", fmt.Sprintf("Testify: %s", code))
	params.Set("fmt", "3") // формат JSON-ответа

	finalURL := fmt.Sprintf("%s?%s", s.cfg.SMS.BaseURL, params.Encode())

	resp, err := http.Get(finalURL)
	if err != nil {
		return apperrors.NewServerError("error sending SMS: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("SMS sending failed with status code: %d", resp.StatusCode)
		return apperrors.NewServerError(errMsg, nil)
	}

	return nil
}
