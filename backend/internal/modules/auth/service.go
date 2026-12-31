package auth

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/uniswap-ethiopia/backend/internal/platform/security"
)

var (
	ErrInvalidCredentials        = errors.New("invalid University ID or password")
	ErrInvalidRegistration       = errors.New("invalid student registration details")
	ErrInvalidCurrentPassword    = errors.New("current password is incorrect")
	ErrInvalidNewPassword        = errors.New("new password does not meet requirements")
	ErrPasswordChangeNotRequired = errors.New("temporary password change is not available")
)

type Service struct {
	repository authRepository
	jwt        *security.JWTService
	refreshTTL time.Duration
}

type RegisterStudentParams struct {
	FullName            string
	Email               string
	Password            string
	UniversityID        string
	UniversityStudentID string
	DepartmentID        string
	YearOfStudy         int
	Semester            int
	CGPA                float64
}

type AuthResult struct {
	UserID             string
	Role               string
	AccessToken        string
	RefreshToken       string
	MustChangePassword bool
}

func NewService(
	repository authRepository,
	jwtService *security.JWTService,
	refreshTTL time.Duration,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New("authentication repository is required")
	}

	if jwtService == nil {
		return nil, errors.New("JWT service is required")
	}

	if refreshTTL <= 0 {
		return nil, errors.New("refresh token lifetime must be positive")
	}

	return &Service{
		repository: repository,
		jwt:        jwtService,
		refreshTTL: refreshTTL,
	}, nil
}

func (s *Service) Register(
	ctx context.Context,
	params RegisterStudentParams,
) (AuthResult, error) {
	params.FullName = strings.TrimSpace(params.FullName)
	params.Email = strings.ToLower(strings.TrimSpace(params.Email))
	params.UniversityID = strings.TrimSpace(params.UniversityID)
	params.UniversityStudentID = strings.TrimSpace(params.UniversityStudentID)
	params.DepartmentID = strings.TrimSpace(params.DepartmentID)

	if err := validateRegistration(params); err != nil {
		return AuthResult{}, err
	}

	passwordHash, err := security.HashPassword(params.Password)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash student password: %w", err)
	}

	userID, err := s.repository.CreateStudent(ctx, CreateStudentParams{
		FullName:            params.FullName,
		Email:               params.Email,
		PasswordHash:        passwordHash,
		UniversityID:        params.UniversityID,
		UniversityStudentID: params.UniversityStudentID,
		DepartmentID:        params.DepartmentID,
		YearOfStudy:         params.YearOfStudy,
		Semester:            params.Semester,
		CGPA:                params.CGPA,
	})
	if err != nil {
		return AuthResult{}, err
	}

	refreshToken, err := s.repository.CreateSession(
		ctx,
		userID,
		s.refreshTTL,
	)
	if err != nil {
		return AuthResult{}, fmt.Errorf("create registration session: %w", err)
	}

	accessToken, err := s.jwt.GenerateAccessToken(userID, "STUDENT")
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate registration access token: %w", err)
	}

	return AuthResult{
		UserID:       userID,
		Role:         "STUDENT",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *Service) Login(
	ctx context.Context,
	identifier string,
	password string,
) (AuthResult, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" || password == "" || len(password) > 128 {
		return AuthResult{}, ErrInvalidCredentials
	}

	var user AuthUser
	var err error
	if strings.Contains(identifier, "@") {
		user, err = s.repository.GetStaffByEmail(ctx, strings.ToLower(identifier))
		if err == nil && user.Role != "UNIVERSITY_OFFICER" && user.Role != "SYSTEM_ADMIN" {
			return AuthResult{}, ErrInvalidCredentials
		}
	} else {
		user, err = s.repository.GetStudentByUniversityID(ctx, identifier)
		if err == nil && user.Role != "STUDENT" {
			return AuthResult{}, ErrInvalidCredentials
		}
	}
	if err != nil {
		if errors.Is(err, ErrStudentNotFound) {
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, fmt.Errorf("retrieve account for login: %w", err)
	}
	if !user.IsActive {
		return AuthResult{}, ErrInvalidCredentials
	}

	passwordMatches, err := security.VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return AuthResult{}, fmt.Errorf("verify account password: %w", err)
	}
	if !passwordMatches {
		return AuthResult{}, ErrInvalidCredentials
	}

	refreshToken, err := s.repository.CreateSession(ctx, user.ID, s.refreshTTL)
	if err != nil {
		return AuthResult{}, fmt.Errorf("create login session: %w", err)
	}
	accessToken, err := s.jwt.GenerateAccessTokenWithPasswordChange(user.ID, user.Role, user.MustChangePassword)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate login access token: %w", err)
	}
	return AuthResult{
		UserID: user.ID, Role: user.Role,
		AccessToken:        accessToken,
		RefreshToken:       refreshToken,
		MustChangePassword: user.MustChangePassword,
	}, nil
}

func (s *Service) Refresh(
	ctx context.Context,
	rawRefreshToken string,
) (AuthResult, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return AuthResult{}, ErrInvalidRefreshToken
	}

	user, newRefreshToken, err := s.repository.RotateRefreshToken(
		ctx,
		rawRefreshToken,
		s.refreshTTL,
	)
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			return AuthResult{}, ErrInvalidRefreshToken
		}

		return AuthResult{}, fmt.Errorf("rotate refresh token: %w", err)
	}

	accessToken, err := s.jwt.GenerateAccessTokenWithPasswordChange(user.ID, user.Role, user.MustChangePassword)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate refreshed access token: %w", err)
	}

	return AuthResult{
		UserID:             user.ID,
		Role:               user.Role,
		AccessToken:        accessToken,
		RefreshToken:       newRefreshToken,
		MustChangePassword: user.MustChangePassword,
	}, nil
}

func (s *Service) ChangeTemporaryPassword(
	ctx context.Context,
	userID, currentPassword, newPassword string,
) (AuthResult, error) {
	if strings.TrimSpace(userID) == "" ||
		currentPassword == "" ||
		len(newPassword) < 8 ||
		len(newPassword) > 128 ||
		currentPassword == newPassword {
		return AuthResult{}, ErrInvalidNewPassword
	}

	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrStudentNotFound) {
			return AuthResult{}, ErrPasswordChangeNotRequired
		}
		return AuthResult{}, fmt.Errorf("retrieve officer for password change: %w", err)
	}
	if !user.IsActive || user.Role != "UNIVERSITY_OFFICER" || !user.MustChangePassword {
		return AuthResult{}, ErrPasswordChangeNotRequired
	}

	matches, err := security.VerifyPassword(currentPassword, user.PasswordHash)
	if err != nil {
		return AuthResult{}, fmt.Errorf("verify current officer password: %w", err)
	}
	if !matches {
		return AuthResult{}, ErrInvalidCurrentPassword
	}

	passwordHash, err := security.HashPassword(newPassword)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash new officer password: %w", err)
	}
	if err := s.repository.UpdateTemporaryPassword(ctx, user.ID, passwordHash); err != nil {
		return AuthResult{}, err
	}

	refreshToken, err := s.repository.CreateSession(ctx, user.ID, s.refreshTTL)
	if err != nil {
		return AuthResult{}, fmt.Errorf("create session after password change: %w", err)
	}
	accessToken, err := s.jwt.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate access token after password change: %w", err)
	}

	return AuthResult{
		UserID:             user.ID,
		Role:               user.Role,
		AccessToken:        accessToken,
		RefreshToken:       refreshToken,
		MustChangePassword: false,
	}, nil
}

func (s *Service) Logout(
	ctx context.Context,
	rawRefreshToken string,
) error {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil
	}

	if err := s.repository.RevokeRefreshToken(ctx, rawRefreshToken); err != nil {
		return fmt.Errorf("logout student session: %w", err)
	}

	return nil
}

func validateRegistration(params RegisterStudentParams) error {
	if params.FullName == "" || len(params.FullName) > 200 {
		return ErrInvalidRegistration
	}

	if params.Email == "" || len(params.Email) > 255 {
		return ErrInvalidRegistration
	}

	normalizedEmail := strings.TrimSpace(params.Email)
	email, err := mail.ParseAddress(normalizedEmail)
	if err != nil || email.Address != normalizedEmail {
		return ErrInvalidRegistration
	}

	if len(params.Password) < 8 || len(params.Password) > 128 {
		return ErrInvalidRegistration
	}

	if params.UniversityStudentID == "" ||
		len(params.UniversityStudentID) > 100 {
		return ErrInvalidRegistration
	}

	if _, err := uuid.Parse(params.UniversityID); err != nil {
		return ErrInvalidRegistration
	}

	if _, err := uuid.Parse(params.DepartmentID); err != nil {
		return ErrInvalidRegistration
	}

	if params.YearOfStudy < 1 || params.YearOfStudy > 7 {
		return ErrInvalidRegistration
	}

	if params.Semester < 1 || params.Semester > 2 {
		return ErrInvalidRegistration
	}

	if math.IsNaN(params.CGPA) || math.IsInf(params.CGPA, 0) || params.CGPA < 0 || params.CGPA > 4 {
		return ErrInvalidRegistration
	}

	return nil
}
