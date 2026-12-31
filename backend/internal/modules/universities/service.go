package universities

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

var ErrInvalidUniversityID = errors.New("invalid university ID")

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListUniversities(ctx context.Context) ([]University, error) {
	return s.repository.ListActive(ctx)
}

func (s *Service) ListDepartments(ctx context.Context, universityID string) ([]Department, error) {
	universityID = strings.TrimSpace(universityID)

	if _, err := uuid.Parse(universityID); err != nil {
		return nil, ErrInvalidUniversityID
	}

	return s.repository.ListActiveDepartments(ctx, universityID)
}
