package email

import (
	"strings"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/pkg/email/templates"
	"gopkg.in/gomail.v2"
)

type EmailService struct {
	cfg    *config.EmailConfig
	client *gomail.Dialer
}

func NewEmailService(cfg *config.EmailConfig) *EmailService {
	return &EmailService{
		cfg:    cfg,
		client: gomail.NewDialer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword),
	}
}

func (s *EmailService) SendAccountVerificationEmail(to, otpCode string) error {
	emailBody := templates.AccountVerificationEmailTemplate
	emailBody = strings.ReplaceAll(emailBody, "{{OTP_CODE}}", otpCode)
	return s.sendEmail(to, templates.AccountVerificationEmailSubject, emailBody)
}

func (s *EmailService) SendPasswordResetEmail(to, otpCode string) error {
	emailBody := templates.AccountVerificationEmailTemplate
	emailBody = strings.ReplaceAll(emailBody, "{{OTP_CODE}}", otpCode)
	return s.sendEmail(to, templates.PasswordResetEmailSubject, emailBody)
}

func (s *EmailService) sendEmail(to, subject, body string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", s.cfg.SMTPUser)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", body)
	return s.client.DialAndSend(msg)
}
