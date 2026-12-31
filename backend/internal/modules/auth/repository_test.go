package auth

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestMapRegistrationError(t *testing.T) {
	tests := []struct {
		name          string
		constraint    string
		expectedError error
	}{
		{
			name:          "duplicate email",
			constraint:    "uq_users_email_lower",
			expectedError: ErrEmailTaken,
		},
		{
			name:          "duplicate university student ID",
			constraint:    "uq_student_university_student_id",
			expectedError: ErrUniversityIDTaken,
		},
		{
			name:       "unrelated unique constraint",
			constraint: "some_other_constraint",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pgErr := &pgconn.PgError{
				Code:           "23505",
				ConstraintName: tt.constraint,
			}

			err := mapRegistrationError(pgErr)

			if tt.expectedError != nil {
				if !errors.Is(err, tt.expectedError) {
					t.Fatalf("expected %v, got %v", tt.expectedError, err)
				}
				return
			}

			if errors.Is(err, ErrEmailTaken) ||
				errors.Is(err, ErrUniversityIDTaken) {
				t.Fatalf("unexpected duplicate-registration error: %v", err)
			}

			var actualPgErr *pgconn.PgError
			if !errors.As(err, &actualPgErr) {
				t.Fatalf("expected original PostgreSQL error to be preserved, got %v", err)
			}
		})
	}
}
