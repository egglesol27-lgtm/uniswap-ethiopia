package auth

import (
	"context"
	"time"
)

type authRepository interface {
	CreateStudent(ctx context.Context, params CreateStudentParams) (string, error)
	GetStudentByUniversityID(ctx context.Context, universityStudentID string) (AuthUser, error)
	GetStaffByEmail(ctx context.Context, email string) (AuthUser, error)
	GetUserByID(ctx context.Context, userID string) (AuthUser, error)
	UpdateTemporaryPassword(ctx context.Context, userID, passwordHash string) error
	CreateSession(ctx context.Context, userID string, refreshTTL time.Duration) (string, error)
	RotateRefreshToken(ctx context.Context, rawToken string, refreshTTL time.Duration) (AuthUser, string, error)
	RevokeRefreshToken(ctx context.Context, rawToken string) error
}
