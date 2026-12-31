package admin

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) authorize(c *gin.Context) bool {
	role, ok := c.Get("authenticated_user_role")
	if !ok || role != "SYSTEM_ADMIN" {
		c.JSON(http.StatusForbidden, gin.H{"error": "system administrator access required"})
		return false
	}
	return true
}

func (h *Handler) Dashboard(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	var users, students, officers, universities, activeUniversities int64
	var agreements, pending, approved, rejected int64

	err := h.db.QueryRow(c.Request.Context(), `
SELECT
(SELECT COUNT(*) FROM users),
(SELECT COUNT(*) FROM student_profiles),
(SELECT COUNT(*) FROM university_officers),
(SELECT COUNT(*) FROM universities),
(SELECT COUNT(*) FROM universities WHERE is_active = TRUE),
(SELECT COUNT(*) FROM exchange_agreements),
(SELECT COUNT(*) FROM exchange_agreements WHERE status IN ('PENDING_STUDENT','PENDING_UNIVERSITY')),
(SELECT COUNT(*) FROM exchange_agreements WHERE status = 'APPROVED'),
(SELECT COUNT(*) FROM exchange_agreements WHERE status = 'REJECTED')
`).Scan(&users, &students, &officers, &universities, &activeUniversities,
		&agreements, &pending, &approved, &rejected)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load dashboard"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users, "students": students, "university_officers": officers,
		"universities": universities, "active_universities": activeUniversities,
		"agreements": agreements, "pending_agreements": pending,
		"approved_agreements": approved, "rejected_agreements": rejected,
	})
}

func (h *Handler) ListUniversities(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	rows, err := h.db.Query(c.Request.Context(), `
SELECT id, name, code, COALESCE(region,''), COALESCE(city,''), is_active
FROM universities ORDER BY name
`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load universities"})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var id, name, code, region, city string
		var active bool
		if err := rows.Scan(&id, &name, &code, &region, &city, &active); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read universities"})
			return
		}
		items = append(items, gin.H{
			"id": id, "name": name, "code": code,
			"region": region, "city": city, "is_active": active,
		})
	}
	if rows.Err() != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read universities"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"universities": items})
}

func (h *Handler) CreateUniversity(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	var request struct {
		Name   string `json:"name"`
		Code   string `json:"code"`
		Region string `json:"region"`
		City   string `json:"city"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Code = strings.ToUpper(strings.TrimSpace(request.Code))
	request.Region = strings.TrimSpace(request.Region)
	request.City = strings.TrimSpace(request.City)

	if request.Name == "" || len(request.Name) > 200 ||
		request.Code == "" || len(request.Code) > 30 ||
		len(request.Region) > 100 || len(request.City) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid university details"})
		return
	}

	var id string
	err := h.db.QueryRow(c.Request.Context(), `
INSERT INTO universities (name, code, region, city)
VALUES ($1, $2, NULLIF($3,''), NULLIF($4,''))
RETURNING id
`, request.Name, request.Code, request.Region, request.City).Scan(&id)

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "unable to create university; verify its code is unique"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id": id, "name": request.Name, "code": request.Code,
		"region": request.Region, "city": request.City, "is_active": true,
	})
}

func (h *Handler) UpdateUniversity(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid university ID"})
		return
	}

	var request struct {
		Name   string `json:"name"`
		Code   string `json:"code"`
		Region string `json:"region"`
		City   string `json:"city"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Code = strings.ToUpper(strings.TrimSpace(request.Code))
	request.Region = strings.TrimSpace(request.Region)
	request.City = strings.TrimSpace(request.City)

	if request.Name == "" || len(request.Name) > 200 ||
		request.Code == "" || len(request.Code) > 30 ||
		len(request.Region) > 100 || len(request.City) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid university details"})
		return
	}

	var university struct {
		ID       string
		Name     string
		Code     string
		Region   string
		City     string
		IsActive bool
	}

	err = h.db.QueryRow(c.Request.Context(), `
UPDATE universities
SET name = $1, code = $2, region = NULLIF($3,''), city = NULLIF($4,''),
    updated_at = NOW()
WHERE id = $5
RETURNING id, name, code, COALESCE(region,''), COALESCE(city,''), is_active
`, request.Name, request.Code, request.Region, request.City, id).
		Scan(&university.ID, &university.Name, &university.Code,
			&university.Region, &university.City, &university.IsActive)

	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "university not found"})
			return
		}
		if dbErr, ok := err.(*pgconn.PgError); ok && dbErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "university code already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to update university"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id": university.ID, "name": university.Name, "code": university.Code,
		"region": university.Region, "city": university.City,
		"is_active": university.IsActive,
	})
}
func (h *Handler) SetUniversityStatus(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid university ID"})
		return
	}

	var request struct {
		Active *bool `json:"active"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || request.Active == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "active must be true or false"})
		return
	}

	tag, err := h.db.Exec(c.Request.Context(),
		`UPDATE universities SET is_active = $1, updated_at = NOW() WHERE id = $2`,
		*request.Active, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to update university"})
		return
	}
	if tag.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "university not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id.String(), "is_active": *request.Active})
}
