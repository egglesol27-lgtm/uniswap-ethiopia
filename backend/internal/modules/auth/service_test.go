package auth

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/uniswap-ethiopia/backend/internal/platform/security"
)

type fakeAuthRepository struct {
	createdStudent CreateStudentParams
	user           AuthUser
	userErr        error
	createErr      error
	sessionErr     error
	rotateErr      error
	revokeErr      error
	refreshToken   string
	rotatedUser    AuthUser
	rotatedToken   string
	revokedToken   string
	createCalls    int
	sessionCalls   int
	rotateCalls    int
	revokeCalls    int
}

func (f *fakeAuthRepository) CreateStudent(
	_ context.Context,
	params CreateStudentParams,
) (string, error) {
	f.createCalls++
	f.createdStudent = params
	if f.createErr != nil {
		return "", f.createErr
	}
	return f.user.ID, nil
}

func (f *fakeAuthRepository) GetStudentByUniversityID(
	_ context.Context,
	_ string,
) (AuthUser, error) {
	return f.user, f.userErr
}

func (f *fakeAuthRepository) GetStaffByEmail(_ context.Context, _ string) (AuthUser, error) {
	return f.user, f.userErr
}
func (f *fakeAuthRepository) GetUserByID(_ context.Context, _ string) (AuthUser, error) {
	return f.user, f.userErr
}

func (f *fakeAuthRepository) UpdateTemporaryPassword(_ context.Context, _, _ string) error {
	return nil
}

func (f *fakeAuthRepository) CreateSession(
	_ context.Context,
	_ string,
	_ time.Duration,
) (string, error) {
	f.sessionCalls++
	if f.sessionErr != nil {
		return "", f.sessionErr
	}
	return f.refreshToken, nil
}

func (f *fakeAuthRepository) RotateRefreshToken(
	_ context.Context,
	_ string,
	_ time.Duration,
) (AuthUser, string, error) {
	f.rotateCalls++
	if f.rotateErr != nil {
		return AuthUser{}, "", f.rotateErr
	}
	return f.rotatedUser, f.rotatedToken, nil
}

func (f *fakeAuthRepository) RevokeRefreshToken(
	_ context.Context,
	token string,
) error {
	f.revokeCalls++
	f.revokedToken = token
	return f.revokeErr
}

func newTestService(t *testing.T, repository authRepository) *Service {
	t.Helper()

	jwtService, err := security.NewJWTService(
		"test-access-secret-that-is-at-least-32-bytes",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("create JWT service: %v", err)
	}

	service, err := NewService(repository, jwtService, 168*time.Hour)
	if err != nil {
		t.Fatalf("create authentication service: %v", err)
	}

	return service
}

func validRegistrationParams() RegisterStudentParams {
	return RegisterStudentParams{
		FullName:            " Test Student ",
		Email:               " TEST@EXAMPLE.COM ",
		Password:            "StrongPassword123",
		UniversityID:        uuid.NewString(),
		UniversityStudentID: "DMU-2026-001",
		DepartmentID:        uuid.NewString(),
		YearOfStudy:         3,
		Semester:            1,
		CGPA:                3.5,
	}
}

func TestValidateRegistration(t *testing.T) {
	tests := []struct {
		name  string
		alter func(*RegisterStudentParams)
		valid bool
	}{
		{"valid registration", func(_ *RegisterStudentParams) {}, true},
		{"year upper boundary", func(p *RegisterStudentParams) { p.YearOfStudy = 7 }, true},
		{"semester upper boundary", func(p *RegisterStudentParams) { p.Semester = 2 }, true},
		{"missing full name", func(p *RegisterStudentParams) { p.FullName = "" }, false},
		{"invalid email", func(p *RegisterStudentParams) { p.Email = "not-an-email" }, false},
		{"short password", func(p *RegisterStudentParams) { p.Password = "short" }, false},
		{"missing university student ID", func(p *RegisterStudentParams) { p.UniversityStudentID = "" }, false},
		{"invalid university ID", func(p *RegisterStudentParams) { p.UniversityID = "invalid" }, false},
		{"invalid department ID", func(p *RegisterStudentParams) { p.DepartmentID = "invalid" }, false},
		{"year below range", func(p *RegisterStudentParams) { p.YearOfStudy = 0 }, false},
		{"year above range", func(p *RegisterStudentParams) { p.YearOfStudy = 8 }, false},
		{"semester below range", func(p *RegisterStudentParams) { p.Semester = 0 }, false},
		{"semester above range", func(p *RegisterStudentParams) { p.Semester = 3 }, false},
		{"negative CGPA", func(p *RegisterStudentParams) { p.CGPA = -0.1 }, false},
		{"CGPA above four", func(p *RegisterStudentParams) { p.CGPA = 4.1 }, false},
		{"NaN CGPA", func(p *RegisterStudentParams) { p.CGPA = math.NaN() }, false},
		{"positive infinity CGPA", func(p *RegisterStudentParams) { p.CGPA = math.Inf(1) }, false},
		{"negative infinity CGPA", func(p *RegisterStudentParams) { p.CGPA = math.Inf(-1) }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := validRegistrationParams()
			tt.alter(&params)

			err := validateRegistration(params)

			if tt.valid && err != nil {
				t.Fatalf("expected valid registration, got error: %v", err)
			}
			if !tt.valid && !errors.Is(err, ErrInvalidRegistration) {
				t.Fatalf("expected ErrInvalidRegistration, got: %v", err)
			}
		})
	}
}

func TestRegisterSuccess(t *testing.T) {
	userID := uuid.NewString()
	repository := &fakeAuthRepository{
		user:         AuthUser{ID: userID, Role: "STUDENT", IsActive: true},
		refreshToken: "test-refresh-token",
	}
	service := newTestService(t, repository)

	result, err := service.Register(context.Background(), validRegistrationParams())
	if err != nil {
		t.Fatalf("register student: %v", err)
	}

	if result.UserID != userID || result.Role != "STUDENT" {
		t.Fatalf("unexpected registration result: %+v", result)
	}
	if result.AccessToken == "" || result.RefreshToken != "test-refresh-token" {
		t.Fatal("registration did not return both tokens")
	}
	if repository.createCalls != 1 || repository.sessionCalls != 1 {
		t.Fatal("registration did not create the student and session")
	}
	if repository.createdStudent.PasswordHash == "" ||
		repository.createdStudent.PasswordHash == "StrongPassword123" {
		t.Fatal("password was not securely hashed")
	}
	if repository.createdStudent.Email != "test@example.com" {
		t.Fatalf("email was not normalized: %q", repository.createdStudent.Email)
	}
	if repository.createdStudent.FullName != "Test Student" {
		t.Fatalf("full name was not trimmed: %q", repository.createdStudent.FullName)
	}
}

func TestRegisterRejectsInvalidInputBeforeRepositoryCall(t *testing.T) {
	repository := &fakeAuthRepository{}
	service := newTestService(t, repository)

	params := validRegistrationParams()
	params.CGPA = math.NaN()

	_, err := service.Register(context.Background(), params)

	if !errors.Is(err, ErrInvalidRegistration) {
		t.Fatalf("expected ErrInvalidRegistration, got: %v", err)
	}
	if repository.createCalls != 0 {
		t.Fatal("repository was called with invalid registration data")
	}
}

func TestRegisterReturnsRepositoryError(t *testing.T) {
	expected := errors.New("database unavailable")
	repository := &fakeAuthRepository{createErr: expected}
	service := newTestService(t, repository)

	_, err := service.Register(context.Background(), validRegistrationParams())

	if !errors.Is(err, expected) {
		t.Fatalf("expected repository error, got: %v", err)
	}
	if repository.sessionCalls != 0 {
		t.Fatal("session should not be created after registration failure")
	}
}

func TestLoginSuccess(t *testing.T) {
	userID := uuid.NewString()
	passwordHash, err := security.HashPassword("StrongPassword123")
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}

	repository := &fakeAuthRepository{
		user: AuthUser{
			ID:           userID,
			Role:         "STUDENT",
			PasswordHash: passwordHash,
			IsActive:     true,
		},
		refreshToken: "login-refresh-token",
	}
	service := newTestService(t, repository)

	result, err := service.Login(context.Background(), " DMU-2026-001 ", "StrongPassword123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	if result.UserID != userID || result.Role != "STUDENT" {
		t.Fatalf("unexpected login result: %+v", result)
	}
	if result.AccessToken == "" || result.RefreshToken != "login-refresh-token" {
		t.Fatal("login did not return both tokens")
	}
	if repository.sessionCalls != 1 {
		t.Fatal("login did not create a session")
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	passwordHash, err := security.HashPassword("StrongPassword123")
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}

	tests := []struct {
		name      string
		user      AuthUser
		userErr   error
		studentID string
		password  string
	}{
		{
			name:      "incorrect password",
			user:      AuthUser{ID: uuid.NewString(), Role: "STUDENT", PasswordHash: passwordHash, IsActive: true},
			studentID: "DMU-2026-001",
			password:  "WrongPassword123",
		},
		{
			name:      "inactive account",
			user:      AuthUser{ID: uuid.NewString(), Role: "STUDENT", PasswordHash: passwordHash, IsActive: false},
			studentID: "DMU-2026-001",
			password:  "StrongPassword123",
		},
		{
			name:      "unknown account",
			userErr:   ErrStudentNotFound,
			studentID: "UNKNOWN",
			password:  "StrongPassword123",
		},
		{
			name:      "empty university ID",
			studentID: "",
			password:  "StrongPassword123",
		},
		{
			name:      "empty password",
			studentID: "DMU-2026-001",
			password:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &fakeAuthRepository{user: tt.user, userErr: tt.userErr}
			service := newTestService(t, repository)

			_, err := service.Login(context.Background(), tt.studentID, tt.password)

			if !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("expected ErrInvalidCredentials, got: %v", err)
			}
			if repository.sessionCalls != 0 {
				t.Fatal("invalid credentials must not create a session")
			}
		})
	}
}

func TestRefreshSuccess(t *testing.T) {
	userID := uuid.NewString()
	repository := &fakeAuthRepository{
		rotatedUser:  AuthUser{ID: userID, Role: "STUDENT", IsActive: true},
		rotatedToken: "rotated-refresh-token",
	}
	service := newTestService(t, repository)

	result, err := service.Refresh(context.Background(), "old-refresh-token")
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}

	if result.UserID != userID || result.RefreshToken != "rotated-refresh-token" {
		t.Fatalf("unexpected refresh result: %+v", result)
	}
	if result.AccessToken == "" || repository.rotateCalls != 1 {
		t.Fatal("refresh did not generate an access token and rotate the session")
	}
}

func TestRefreshRejectsEmptyToken(t *testing.T) {
	repository := &fakeAuthRepository{}
	service := newTestService(t, repository)

	_, err := service.Refresh(context.Background(), "  ")

	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("expected ErrInvalidRefreshToken, got: %v", err)
	}
	if repository.rotateCalls != 0 {
		t.Fatal("repository should not be called for an empty token")
	}
}

func TestRefreshRejectsInvalidToken(t *testing.T) {
	repository := &fakeAuthRepository{rotateErr: ErrInvalidRefreshToken}
	service := newTestService(t, repository)

	_, err := service.Refresh(context.Background(), "invalid-token")

	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("expected ErrInvalidRefreshToken, got: %v", err)
	}
}

func TestLogoutSuccess(t *testing.T) {
	repository := &fakeAuthRepository{}
	service := newTestService(t, repository)

	err := service.Logout(context.Background(), "refresh-token")
	if err != nil {
		t.Fatalf("logout: %v", err)
	}

	if repository.revokeCalls != 1 || repository.revokedToken != "refresh-token" {
		t.Fatal("logout did not revoke the supplied refresh token")
	}
}

func TestLogoutEmptyToken(t *testing.T) {
	repository := &fakeAuthRepository{}
	service := newTestService(t, repository)

	if err := service.Logout(context.Background(), "  "); err != nil {
		t.Fatalf("logout with empty token: %v", err)
	}
	if repository.revokeCalls != 0 {
		t.Fatal("repository should not be called for an empty token")
	}
}

func TestNewServiceRejectsMissingDependencies(t *testing.T) {
	jwtService, err := security.NewJWTService(
		"test-access-secret-that-is-at-least-32-bytes",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("create JWT service: %v", err)
	}

	if _, err := NewService(nil, jwtService, time.Hour); err == nil {
		t.Fatal("expected error for missing repository")
	}

	repository := &fakeAuthRepository{}
	if _, err := NewService(repository, nil, time.Hour); err == nil {
		t.Fatal("expected error for missing JWT service")
	}

	if _, err := NewService(repository, jwtService, 0); err == nil {
		t.Fatal("expected error for invalid refresh token lifetime")
	}
}
