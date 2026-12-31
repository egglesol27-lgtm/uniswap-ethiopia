package preferences

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct{ db *pgxpool.Pool }

func NewHandler(db *pgxpool.Pool) *Handler { return &Handler{db: db} }

func student(c *gin.Context) (string, bool) {
	id, _ := c.Get("authenticated_user_id")
	role, _ := c.Get("authenticated_user_role")
	value, ok := id.(string)
	if role != "STUDENT" || !ok || value == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "student access required"})
		return "", false
	}
	return value, true
}

type preferenceResponse struct {
	UniversityID string  `json:"desired_university_id"`
	DepartmentID string  `json:"desired_department_id"`
	Year         int16   `json:"desired_year_of_study"`
	Semester     int16   `json:"desired_semester"`
	MinimumCGPA  float64 `json:"minimum_cgpa"`
	Campus       string  `json:"desired_campus"`
	Active       bool    `json:"is_active"`
	Locked       bool    `json:"is_locked"`
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := student(c)
	if !ok {
		return
	}

	var p preferenceResponse
	err := h.db.QueryRow(c.Request.Context(), `
SELECT desired_university_id, desired_department_id,
desired_year_of_study, desired_semester, minimum_cgpa,
COALESCE(desired_campus,''), is_active,
EXISTS (
SELECT 1
FROM exchange_agreements a
WHERE a.status = 'APPROVED'
  AND (a.initiator_student_id = $1 OR a.partner_student_id = $1)
)
FROM student_exchange_preferences
WHERE user_id = $1`, id).Scan(
		&p.UniversityID, &p.DepartmentID, &p.Year, &p.Semester,
		&p.MinimumCGPA, &p.Campus, &p.Active, &p.Locked,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "exchange preferences not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to retrieve exchange preferences"})
		return
	}

	c.JSON(http.StatusOK, p)
}

type request struct {
	UniversityID string  `json:"desired_university_id" binding:"required"`
	DepartmentID string  `json:"desired_department_id" binding:"required"`
	Year         int     `json:"desired_year_of_study" binding:"required,min=1,max=7"`
	Semester     int     `json:"desired_semester" binding:"required,min=1,max=2"`
	MinimumCGPA  float64 `json:"minimum_cgpa"`
	Campus       string  `json:"desired_campus"`
	Active       *bool   `json:"is_active"`
}

func (h *Handler) Save(c *gin.Context) {
	id, ok := student(c)
	if !ok {
		return
	}

	var v request
	if c.ShouldBindJSON(&v) != nil || v.MinimumCGPA < 0 || v.MinimumCGPA > 4 || len(v.Campus) > 150 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid exchange preferences"})
		return
	}

	var locked bool
	err := h.db.QueryRow(c.Request.Context(), `
SELECT EXISTS (
SELECT 1
FROM exchange_agreements a
WHERE a.status = 'APPROVED'
  AND (a.initiator_student_id = $1 OR a.partner_student_id = $1)
)`, id).Scan(&locked)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not verify exchange preference status"})
		return
	}
	if locked {
		c.JSON(http.StatusConflict, gin.H{"error": "preferences are locked because your exchange has been approved by both universities"})
		return
	}

	active := true
	if v.Active != nil {
		active = *v.Active
	}

	tag, err := h.db.Exec(c.Request.Context(), `
INSERT INTO student_exchange_preferences
(user_id,desired_university_id,desired_department_id,desired_year_of_study,
desired_semester,minimum_cgpa,desired_campus,is_active,updated_at)
SELECT $1,$2,$3,$4,$5,$6,NULLIF($7,''),$8,NOW()
WHERE EXISTS (
SELECT 1
FROM student_profiles
WHERE user_id = $1 AND university_id <> $2
)
AND NOT EXISTS (
SELECT 1
FROM exchange_agreements a
WHERE a.status = 'APPROVED'
  AND (a.initiator_student_id = $1 OR a.partner_student_id = $1)
)
ON CONFLICT(user_id) DO UPDATE SET
desired_university_id=EXCLUDED.desired_university_id,
desired_department_id=EXCLUDED.desired_department_id,
desired_year_of_study=EXCLUDED.desired_year_of_study,
desired_semester=EXCLUDED.desired_semester,
minimum_cgpa=EXCLUDED.minimum_cgpa,
desired_campus=EXCLUDED.desired_campus,
is_active=EXCLUDED.is_active,updated_at=NOW()`,
		id, v.UniversityID, v.DepartmentID, v.Year, v.Semester,
		v.MinimumCGPA, v.Campus, active,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && (pgErr.Code == "22P02" || pgErr.Code == "23503" || pgErr.Code == "23514") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid university or department selection"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to save exchange preferences"})
		return
	}
	if tag.RowsAffected() == 0 {
		err = h.db.QueryRow(c.Request.Context(), `
SELECT EXISTS (
SELECT 1
FROM exchange_agreements a
WHERE a.status = 'APPROVED'
  AND (a.initiator_student_id = $1 OR a.partner_student_id = $1)
)`, id).Scan(&locked)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not verify exchange preference status"})
			return
		}
		if locked {
			c.JSON(http.StatusConflict, gin.H{"error": "preferences are locked because your exchange has been approved by both universities"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "target university must differ from your current university"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "exchange preferences saved"})
}
