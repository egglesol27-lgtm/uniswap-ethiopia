package admin

import (
	"net/http"
	"net/mail"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/uniswap-ethiopia/backend/internal/platform/security"
)

type officerHandler struct {
	db *pgxpool.Pool
}

func (h *Handler) ListOfficers(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	rows, err := h.db.Query(c.Request.Context(), `
SELECT u.id, u.full_name, u.email, u.is_active,
       uo.university_id, un.name, un.code
FROM university_officers uo
JOIN users u ON u.id = uo.user_id
JOIN universities un ON un.id = uo.university_id
ORDER BY un.name, u.full_name, u.email
`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load officers"})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var id, name, email, universityID, universityName, universityCode string
		var active bool
		if err := rows.Scan(&id, &name, &email, &active, &universityID, &universityName, &universityCode); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read officers"})
			return
		}
		items = append(items, gin.H{
			"id": id, "full_name": name, "email": email, "is_active": active,
			"university_id": universityID, "university_name": universityName,
			"university_code": universityCode,
		})
	}
	if rows.Err() != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read officers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"officers": items})
}

func (h *Handler) CreateOfficer(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	var request struct {
		FullName     string `json:"full_name"`
		Email        string `json:"email"`
		Password     string `json:"password"`
		UniversityID string `json:"university_id"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	request.FullName = strings.TrimSpace(request.FullName)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.UniversityID = strings.TrimSpace(request.UniversityID)

	parsedEmail, emailErr := mail.ParseAddress(request.Email)
	if request.FullName == "" || len(request.FullName) > 200 ||
		emailErr != nil || parsedEmail.Address != request.Email ||
		len(request.Email) > 255 || len(request.Password) < 8 ||
		len(request.Password) > 128 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide a valid name, email, and password between 8 and 128 characters"})
		return
	}

	universityID, err := uuid.Parse(request.UniversityID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid university ID"})
		return
	}

	passwordHash, err := security.HashPassword(request.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password does not meet security requirements"})
		return
	}

	ctx := c.Request.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create officer"})
		return
	}
	defer tx.Rollback(ctx)

	var universityActive bool
	err = tx.QueryRow(ctx,
		`SELECT is_active FROM universities WHERE id = $1 FOR SHARE`,
		universityID,
	).Scan(&universityActive)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "university not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to verify university"})
		return
	}
	if !universityActive {
		c.JSON(http.StatusConflict, gin.H{"error": "cannot assign an officer to an inactive university"})
		return
	}

	var officerID string
	err = tx.QueryRow(ctx, `
INSERT INTO users (role, full_name, email, password_hash, must_change_password)
VALUES ('UNIVERSITY_OFFICER', $1, $2, $3, TRUE)
RETURNING id
`, request.FullName, request.Email, passwordHash).Scan(&officerID)
	if err != nil {
		if dbErr, ok := err.(*pgconn.PgError); ok && dbErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "an account with this email already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create officer account"})
		return
	}

	_, err = tx.Exec(ctx, `
INSERT INTO university_officers (user_id, university_id)
VALUES ($1, $2)
`, officerID, universityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to assign officer to university"})
		return
	}

	if err := tx.Commit(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to complete officer creation"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id": officerID, "full_name": request.FullName, "email": request.Email,
		"is_active": true, "university_id": universityID.String(),
	})
}

func (h *Handler) SetOfficerStatus(c *gin.Context) {
	if !h.authorize(c) {
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid officer ID"})
		return
	}

	var request struct {
		Active *bool `json:"active"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || request.Active == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "active must be true or false"})
		return
	}

	tag, err := h.db.Exec(c.Request.Context(), `
UPDATE users
SET is_active = $1, updated_at = NOW()
WHERE id = $2
  AND role = 'UNIVERSITY_OFFICER'
  AND EXISTS (SELECT 1 FROM university_officers WHERE user_id = users.id)
`, *request.Active, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to update officer"})
		return
	}
	if tag.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "officer not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id.String(), "is_active": *request.Active})
}
