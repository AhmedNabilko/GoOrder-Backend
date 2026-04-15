package sms

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/pkg/sms/templates"
)

type SMSService struct {
	cfg    *config.SMSConfig
	client *http.Client
}

func NewSMSService(cfg *config.SMSConfig) *SMSService {
	return &SMSService{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

func (s *SMSService) SendVerificationSMS(to, otpCode string) error {
	message := strings.ReplaceAll(templates.AccountVerificationSMSTemplate, "{{OTP_CODE}}", otpCode)
	return s.sendSMS(to, message)
}

func (s *SMSService) SendPasswordResetSMS(to, otpCode string) error {
	message := strings.ReplaceAll(templates.PasswordResetSMSTemplate, "{{OTP_CODE}}", otpCode)
	return s.sendSMS(to, message)
}

func (s *SMSService) sendSMS(to, message string) error {
	req, err := http.NewRequest("GET", s.cfg.ApiUrl, nil)
	if err != nil {
		return err
	}

	q := url.Values{}
	q.Set("api_key", s.cfg.ApiKey)
	q.Set("to", normalizePhoneNumber(to))
	q.Set("message", message)
	q.Set("from", s.cfg.SenderID)
	q.Set("username", s.cfg.ApiEmail)
	q.Set("password", s.cfg.ApiPassword)

	req.URL.RawQuery = q.Encode()

	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body := make([]byte, 1024)
	_, err = res.Body.Read(body)
	if err != nil && err.Error() != "EOF" {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send SMS: %s", res.Status)
	}
	return nil
}

func normalizePhoneNumber(phone string) string {
	phone = strings.TrimSpace(phone)
	phone = strings.ReplaceAll(phone, "+", "")
	return phone
}
