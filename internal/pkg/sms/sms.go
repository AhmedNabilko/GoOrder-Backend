package sms

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/pkg/sms/templates"
)

type SMSService struct {
	cfg    *config.SMSConfig
	client *http.Client
}

func NewSMSService(cfg *config.SMSConfig) *SMSService {
	transport := &http.Transport{}
	tlsConfig := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: cfg.InsecureTLS,
	}

	if cfg.CACertPEM != "" {
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}

		if pemData, readErr := os.ReadFile(cfg.CACertPEM); readErr == nil {
			if pool.AppendCertsFromPEM(pemData) {
				tlsConfig.RootCAs = pool
			}
		}
	}

	transport.TLSClientConfig = tlsConfig

	return &SMSService{
		cfg: cfg,
		client: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: transport,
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
