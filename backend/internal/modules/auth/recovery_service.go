package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"crypto/tls"

	"github.com/uniswap-ethiopia/backend/internal/config"
	"github.com/uniswap-ethiopia/backend/internal/platform/security"
)

var ErrRecoveryEmailUnavailable = errors.New("password recovery email is not configured")

type recoveryRepository interface {
	FindStudentRecoveryAccount(context.Context, string, string) (RecoveryAccount, error)
	FindOfficerRecoveryAccount(context.Context, string) (RecoveryAccount, error)
	CreateOfficerRecoveryRequest(context.Context, string) (string, error)
	ListPendingOfficerRecoveryRequests(context.Context) ([]OfficerRecoveryRequest, error)
	PrepareOfficerReset(context.Context, string, string, string, time.Time) (RecoveryAccount, error)
	MarkOfficerResetDelivered(context.Context, string, string, string) error
	FailOfficerResetDelivery(context.Context, string, string, string) error
	CompletePasswordReset(context.Context, string, string) error
	CreateStudentResetToken(context.Context, string, string, time.Time) error
}

type RecoveryService struct {
	repository recoveryRepository
	config     config.Config
}

func NewRecoveryService(repository *RecoveryRepository, cfg config.Config) *RecoveryService {
	return &RecoveryService{repository: repository, config: cfg}
}

const passwordResetTTL = 30 * time.Minute

func newPasswordResetToken() (string, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generate password reset token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, security.HashPasswordResetToken(token), nil
}

func (s *RecoveryService) resetLink(token string) (string, error) {
	if !s.config.SMTPConfigured || strings.TrimSpace(s.config.AppPublicURL) == "" {
		return "", ErrRecoveryEmailUnavailable
	}
	base, err := url.Parse(s.config.AppPublicURL)
	if err != nil || base.Scheme != "https" || base.Host == "" {
		return "", errors.New("APP_PUBLIC_URL must be a valid HTTPS URL")
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/reset-password"
	query := base.Query()
	query.Set("token", token)
	base.RawQuery = query.Encode()
	return base.String(), nil
}

func (s *RecoveryService) sendResetEmail(recipient, token string) error {
	link, err := s.resetLink(token)
	if err != nil {
		return err
	}
	host := s.config.SMTPHost
	address := net.JoinHostPort(host, fmt.Sprintf("%d", s.config.SMTPPort))
	tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}

	client, err := smtp.Dial(address)
	if err != nil {
		return fmt.Errorf("connect to SMTP server: %w", err)
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); !ok {
		return errors.New("SMTP server does not advertise STARTTLS")
	}
	if err := client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("secure SMTP connection: %w", err)
	}
	auth := smtp.PlainAuth("", s.config.SMTPUsername, s.config.SMTPPassword, host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("authenticate with SMTP server: %w", err)
	}
	if err := client.Mail(s.config.SMTPFromEmail); err != nil {
		return fmt.Errorf("set recovery email sender: %w", err)
	}
	if err := client.Rcpt(recipient); err != nil {
		return fmt.Errorf("set recovery email recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("start recovery email delivery: %w", err)
	}
	body := fmt.Sprintf(
		"From: UniSwap Ethiopia <%s>\r\nTo: %s\r\nSubject: UniSwap password reset\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nA password reset was requested for your UniSwap account.\r\n\r\nUse this one-time link within 30 minutes to set a new password:\r\n%s\r\n\r\nIf you did not request this, you can ignore this email.\r\n",
		s.config.SMTPFromEmail, recipient, link,
	)
	if _, err := writer.Write([]byte(body)); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write recovery email: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("deliver recovery email: %w", err)
	}
	return client.Quit()
}

// RequestStudentReset always returns a generic success for unknown accounts.
func (s *RecoveryService) RequestStudentReset(ctx context.Context, studentID, email string) error {
	if !s.config.SMTPConfigured {
		return ErrRecoveryEmailUnavailable
	}
	account, err := s.repository.FindStudentRecoveryAccount(ctx, strings.TrimSpace(studentID), strings.TrimSpace(email))
	if errors.Is(err, ErrRecoveryAccountNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find student recovery account: %w", err)
	}
	if account.Role != "STUDENT" {
		return nil
	}
	token, tokenHash, err := newPasswordResetToken()
	if err != nil {
		return err
	}
	if err := s.repository.CreateStudentResetToken(ctx, account.UserID, tokenHash, time.Now().Add(passwordResetTTL)); err != nil {
		return fmt.Errorf("create student reset token: %w", err)
	}
	if err := s.sendResetEmail(account.Email, token); err != nil {
		return fmt.Errorf("send student reset email: %w", err)
	}
	return nil
}

// RequestOfficerReset creates a pending request; only an admin can authorize delivery.
func (s *RecoveryService) RequestOfficerReset(ctx context.Context, email string) error {
	account, err := s.repository.FindOfficerRecoveryAccount(ctx, strings.TrimSpace(email))
	if errors.Is(err, ErrRecoveryAccountNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find officer recovery account: %w", err)
	}
	if account.Role != "UNIVERSITY_OFFICER" {
		return nil
	}
	_, err = s.repository.CreateOfficerRecoveryRequest(ctx, account.UserID)
	if errors.Is(err, ErrOfficerRecoveryAlreadyPending) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create officer recovery request: %w", err)
	}
	return nil
}

func (s *RecoveryService) ListPendingOfficerRequests(ctx context.Context) ([]OfficerRecoveryRequest, error) {
	return s.repository.ListPendingOfficerRecoveryRequests(ctx)
}

func (s *RecoveryService) AuthorizeOfficerReset(ctx context.Context, requestID, adminID string) error {
	if !s.config.SMTPConfigured {
		return ErrRecoveryEmailUnavailable
	}
	token, tokenHash, err := newPasswordResetToken()
	if err != nil {
		return err
	}
	account, err := s.repository.PrepareOfficerReset(ctx, requestID, adminID, tokenHash, time.Now().Add(passwordResetTTL))
	if err != nil {
		return err
	}
	if err := s.sendResetEmail(account.Email, token); err != nil {
		if rollbackErr := s.repository.FailOfficerResetDelivery(ctx, requestID, account.UserID, tokenHash); rollbackErr != nil {
			return fmt.Errorf("send officer reset email: %v; restore request state: %w", err, rollbackErr)
		}
		return fmt.Errorf("send officer reset email: %w", err)
	}
	if err := s.repository.MarkOfficerResetDelivered(ctx, requestID, account.UserID, tokenHash); err != nil {
		return fmt.Errorf("email sent but recording delivery failed: %w", err)
	}
	return nil
}

func (s *RecoveryService) CompleteReset(ctx context.Context, token, newPassword string) error {
	if strings.TrimSpace(token) == "" {
		return ErrInvalidPasswordResetToken
	}
	passwordHash, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.repository.CompletePasswordReset(ctx, security.HashPasswordResetToken(token), passwordHash)
}
