package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUniversityUnavailable = errors.New("university is unavailable")
	ErrDepartmentUnavailable = errors.New("department is unavailable")
	ErrUniversityIDTaken     = errors.New("university student ID is already registered")
	ErrEmailTaken            = errors.New("email address is already registered")
	ErrStudentNotFound       = errors.New("student account not found")
)

type Repository struct {
	db *pgxpool.Pool
}

type CreateStudentParams struct {
	FullName            string
	Email               string
	PasswordHash        string
	UniversityID        string
	UniversityStudentID string
	DepartmentID        string
	YearOfStudy         int
	Semester            int
	CGPA                float64
}

type AuthUser struct {
	ID                 string
	Role               string
	PasswordHash       string
	IsActive           bool
	MustChangePassword bool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateStudent(
	ctx context.Context,
	params CreateStudentParams,
) (string, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return "", fmt.Errorf("begin student registration transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var universityAvailable bool

	err = tx.QueryRow(ctx, `
SELECT EXISTS (
SELECT 1
FROM universities
WHERE id = $1
  AND is_active = TRUE
)
`, params.UniversityID).Scan(&universityAvailable)
	if err != nil {
		return "", fmt.Errorf("verify university: %w", err)
	}

	if !universityAvailable {
		return "", ErrUniversityUnavailable
	}

	var departmentAvailable bool

	err = tx.QueryRow(ctx, `
SELECT EXISTS (
SELECT 1
FROM departments
WHERE id = $1
  AND university_id = $2
  AND is_active = TRUE
)
`, params.DepartmentID, params.UniversityID).Scan(&departmentAvailable)
	if err != nil {
		return "", fmt.Errorf("verify department: %w", err)
	}

	if !departmentAvailable {
		return "", ErrDepartmentUnavailable
	}

	var userID string

	err = tx.QueryRow(ctx, `
INSERT INTO users (
role,
email,
password_hash
)
VALUES (
'STUDENT'::user_role,
$1,
$2
)
RETURNING id
`, params.Email, params.PasswordHash).Scan(&userID)
	if err != nil {
		return "", mapRegistrationError(err)
	}

	_, err = tx.Exec(ctx, `
INSERT INTO student_profiles (
user_id,
university_id,
full_name,
university_student_id,
department_id,
year_of_study,
semester,
cgpa
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`,
		userID,
		params.UniversityID,
		params.FullName,
		params.UniversityStudentID,
		params.DepartmentID,
		params.YearOfStudy,
		params.Semester,
		params.CGPA,
	)
	if err != nil {
		return "", mapRegistrationError(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit student registration: %w", err)
	}

	return userID, nil
}

func (r *Repository) GetStudentByUniversityID(
	ctx context.Context,
	universityStudentID string,
) (AuthUser, error) {
	var user AuthUser

	err := r.db.QueryRow(ctx, `
SELECT
u.id,
u.role::text,
u.password_hash,
u.is_active,
u.must_change_password
FROM users u
INNER JOIN student_profiles sp ON sp.user_id = u.id
WHERE sp.university_student_id = $1
`, universityStudentID).Scan(
		&user.ID,
		&user.Role,
		&user.PasswordHash,
		&user.IsActive,
		&user.MustChangePassword,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return AuthUser{}, ErrStudentNotFound
	}

	if err != nil {
		return AuthUser{}, fmt.Errorf("find student account: %w", err)
	}

	return user, nil
}

func (r *Repository) GetStaffByEmail(ctx context.Context, email string) (AuthUser, error) {
	var user AuthUser
	err := r.db.QueryRow(ctx, `
SELECT u.id, u.role::text, u.password_hash, u.is_active, u.must_change_password
FROM users u
WHERE lower(u.email) = lower($1)
  AND u.role IN ('UNIVERSITY_OFFICER', 'SYSTEM_ADMIN')
`, email).Scan(&user.ID, &user.Role, &user.PasswordHash, &user.IsActive, &user.MustChangePassword)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthUser{}, ErrStudentNotFound
	}
	if err != nil {
		return AuthUser{}, fmt.Errorf("find staff account: %w", err)
	}
	return user, nil
}

func (r *Repository) GetUserByID(ctx context.Context, userID string) (AuthUser, error) {
	var user AuthUser
	err := r.db.QueryRow(ctx, `
SELECT id, role::text, password_hash, is_active, must_change_password
FROM users
WHERE id = $1
  AND role = 'UNIVERSITY_OFFICER'
`, userID).Scan(
		&user.ID,
		&user.Role,
		&user.PasswordHash,
		&user.IsActive,
		&user.MustChangePassword,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthUser{}, ErrStudentNotFound
	}
	if err != nil {
		return AuthUser{}, fmt.Errorf("find officer account for password change: %w", err)
	}
	return user, nil
}

func (r *Repository) UpdateTemporaryPassword(ctx context.Context, userID, passwordHash string) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin temporary password update: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
UPDATE users
SET password_hash = $2,
    must_change_password = FALSE,
    updated_at = NOW()
WHERE id = $1
  AND role = 'UNIVERSITY_OFFICER'
  AND is_active = TRUE
  AND must_change_password = TRUE
`, userID, passwordHash)
	if err != nil {
		return fmt.Errorf("update temporary password: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrPasswordChangeNotRequired
	}

	_, err = tx.Exec(ctx, `
UPDATE auth_sessions
SET revoked_at = COALESCE(revoked_at, NOW()),
    last_used_at = NOW()
WHERE user_id = $1
  AND revoked_at IS NULL
`, userID)
	if err != nil {
		return fmt.Errorf("revoke previous officer sessions: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit temporary password update: %w", err)
	}
	return nil
}

func mapRegistrationError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return fmt.Errorf("student registration failed: %w", err)
	}

	switch pgErr.ConstraintName {
	case "uq_users_email_lower":
		return ErrEmailTaken
	case "uq_student_university_student_id":
		return ErrUniversityIDTaken
	default:
		return fmt.Errorf("student registration failed: %w", err)
	}
}
