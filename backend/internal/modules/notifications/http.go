package notifications

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) List(c *gin.Context) {
	userID := c.GetString("authenticated_user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	ctx := c.Request.Context()

	var unreadCount int64
	if err := h.db.QueryRow(ctx, `
SELECT COUNT(*)
FROM notifications
WHERE recipient_user_id = $1
  AND is_read = FALSE
`, userID).Scan(&unreadCount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load notifications"})
		return
	}

	rows, err := h.db.Query(ctx, `
SELECT id::text,
       COALESCE(agreement_id::text, ''),
       type,
       title,
       message,
       is_read,
       created_at
FROM notifications
WHERE recipient_user_id = $1
ORDER BY created_at DESC
LIMIT 100
`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load notifications"})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var id, agreementID, notificationType, title, message string
		var isRead bool
		var createdAt interface{}

		if err := rows.Scan(
			&id,
			&agreementID,
			&notificationType,
			&title,
			&message,
			&isRead,
			&createdAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not read notifications"})
			return
		}

		var agreementValue interface{}
		if agreementID != "" {
			agreementValue = agreementID
		}

		items = append(items, gin.H{
			"id":           id,
			"agreement_id": agreementValue,
			"type":         notificationType,
			"title":        title,
			"message":      message,
			"is_read":      isRead,
			"created_at":   createdAt,
		})
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not read notifications"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"notifications": items,
		"unread_count":  unreadCount,
	})
}

func (h *Handler) MarkRead(c *gin.Context) {
	userID := c.GetString("authenticated_user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	result, err := h.db.Exec(c.Request.Context(), `
UPDATE notifications
SET is_read = TRUE
WHERE id = $1::uuid
  AND recipient_user_id = $2
`, c.Param("id"), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update notification"})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Notification not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	userID := c.GetString("authenticated_user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	result, err := h.db.Exec(c.Request.Context(), `
UPDATE notifications
SET is_read = TRUE
WHERE recipient_user_id = $1
  AND is_read = FALSE
`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update notifications"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"updated_count": result.RowsAffected()})
}
