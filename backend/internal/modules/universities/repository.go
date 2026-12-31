package universities

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

type University struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Region string `json:"region"`
	City   string `json:"city"`
}

type Department struct {
	ID           string `json:"id"`
	UniversityID string `json:"university_id"`
	Name         string `json:"name"`
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListActive(ctx context.Context) ([]University, error) {
	rows, err := r.db.Query(ctx, `
SELECT id, name, code, COALESCE(region, ''), COALESCE(city, '')
FROM universities
WHERE is_active = TRUE
ORDER BY name ASC, id ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]University, 0)
	for rows.Next() {
		var item University
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Code,
			&item.Region,
			&item.City,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Repository) ListActiveDepartments(ctx context.Context, universityID string) ([]Department, error) {
	rows, err := r.db.Query(ctx, `
SELECT d.id, d.university_id, d.name
FROM departments d
INNER JOIN universities u ON u.id = d.university_id
WHERE d.university_id = $1
  AND d.is_active = TRUE
  AND u.is_active = TRUE
ORDER BY d.name ASC, d.id ASC
`, universityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Department, 0)
	for rows.Next() {
		var item Department
		if err := rows.Scan(&item.ID, &item.UniversityID, &item.Name); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
