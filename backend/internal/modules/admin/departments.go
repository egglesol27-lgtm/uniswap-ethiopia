package admin

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (h *Handler) ListDepartments(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	universityID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid university ID"})
		return
	}

	var exists bool
	err = h.db.QueryRow(c.Request.Context(),
		`SELECT EXISTS (SELECT 1 FROM universities WHERE id = $1)`,
		universityID,
	).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to verify university"})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "university not found"})
		return
	}

	rows, err := h.db.Query(c.Request.Context(), `
SELECT id, university_id, name, is_active
FROM departments
WHERE university_id = $1
ORDER BY name
`, universityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load departments"})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var id, departmentUniversityID, name string
		var active bool

		if err := rows.Scan(&id, &departmentUniversityID, &name, &active); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read departments"})
			return
		}

		items = append(items, gin.H{
			"id":            id,
			"university_id": departmentUniversityID,
			"name":          name,
			"is_active":     active,
		})
	}
	if rows.Err() != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read departments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"departments": items})
}

func (h *Handler) CreateDepartment(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	universityID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid university ID"})
		return
	}

	var request struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" || len(request.Name) > 200 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "department name must be between 1 and 200 characters"})
		return
	}

	var department struct {
		ID           string
		UniversityID string
		Name         string
		IsActive     bool
	}

	err = h.db.QueryRow(c.Request.Context(), `
INSERT INTO departments (university_id, name)
SELECT id, $2
FROM universities
WHERE id = $1
RETURNING id, university_id, name, is_active
`, universityID, request.Name).Scan(
		&department.ID,
		&department.UniversityID,
		&department.Name,
		&department.IsActive,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "university not found"})
			return
		}
		if dbErr, ok := err.(*pgconn.PgError); ok && dbErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "department already exists in this university"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create department"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":            department.ID,
		"university_id": department.UniversityID,
		"name":          department.Name,
		"is_active":     department.IsActive,
	})
}

func (h *Handler) UpdateDepartment(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	departmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid department ID"})
		return
	}

	var request struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" || len(request.Name) > 200 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "department name must be between 1 and 200 characters"})
		return
	}

	var department struct {
		ID           string
		UniversityID string
		Name         string
		IsActive     bool
	}

	err = h.db.QueryRow(c.Request.Context(), `
UPDATE departments
SET name = $1, updated_at = NOW()
WHERE id = $2
RETURNING id, university_id, name, is_active
`, request.Name, departmentID).Scan(
		&department.ID,
		&department.UniversityID,
		&department.Name,
		&department.IsActive,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "department not found"})
			return
		}
		if dbErr, ok := err.(*pgconn.PgError); ok && dbErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "department name already exists in this university"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to update department"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":            department.ID,
		"university_id": department.UniversityID,
		"name":          department.Name,
		"is_active":     department.IsActive,
	})
}

func (h *Handler) SetDepartmentStatus(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	departmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid department ID"})
		return
	}

	var request struct {
		Active *bool `json:"active"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || request.Active == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "active must be true or false"})
		return
	}

	var active bool
	err = h.db.QueryRow(c.Request.Context(), `
UPDATE departments
SET is_active = $1, updated_at = NOW()
WHERE id = $2
RETURNING is_active
`, *request.Active, departmentID).Scan(&active)

	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "department not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to update department status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":        departmentID.String(),
		"is_active": active,
	})
}
