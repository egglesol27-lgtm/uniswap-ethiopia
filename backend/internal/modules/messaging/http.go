package messaging

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func studentID(c *gin.Context) (string, bool) {
	userID := c.GetString("authenticated_user_id")
	role := c.GetString("authenticated_user_role")

	if userID == "" || role != "STUDENT" {
		c.JSON(http.StatusForbidden, gin.H{"error": "student access required"})
		return "", false
	}
	return userID, true
}

func (h *Handler) approvedParticipant(c *gin.Context, agreementID, userID string) bool {
	var allowed bool

	err := h.db.QueryRow(c.Request.Context(), `
SELECT EXISTS (
SELECT 1
FROM exchange_agreements a
JOIN student_profiles i ON i.user_id = a.initiator_student_id
JOIN student_profiles p ON p.user_id = a.partner_student_id
WHERE a.id = $1::uuid
  AND a.status = 'APPROVED'
  AND (a.initiator_student_id = $2::uuid OR a.partner_student_id = $2::uuid)
  AND i.university_id <> p.university_id
  AND (
SELECT COUNT(DISTINCT d.university_id)
FROM university_agreement_decisions d
WHERE d.agreement_id = a.id
  AND d.decision = 'APPROVED'
  AND d.university_id IN (i.university_id, p.university_id)
  ) = 2
)`, agreementID, userID).Scan(&allowed)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not verify exchange access"})
		return false
	}

	if !allowed {
		c.JSON(http.StatusNotFound, gin.H{"error": "approved exchange conversation not found"})
		return false
	}

	return true
}

func (h *Handler) ListConversations(c *gin.Context) {
	userID, ok := studentID(c)
	if !ok {
		return
	}

	rows, err := h.db.Query(c.Request.Context(), `
SELECT
a.id::text,
partner.user_id::text,
partner.full_name,
u.name,
COALESCE(last_message.body, ''),
COALESCE(last_message.created_at::text, ''),
(
SELECT COUNT(*)
FROM messages unread
WHERE unread.agreement_id = a.id
  AND unread.sender_user_id <> $1::uuid
  AND unread.read_at IS NULL
)
FROM exchange_agreements a
JOIN student_profiles me ON me.user_id = $1::uuid
JOIN student_profiles partner
ON partner.user_id = CASE
WHEN a.initiator_student_id = $1::uuid THEN a.partner_student_id
ELSE a.initiator_student_id
END
JOIN universities u ON u.id = partner.university_id
LEFT JOIN LATERAL (
SELECT body, created_at
FROM messages
WHERE agreement_id = a.id
ORDER BY created_at DESC
LIMIT 1
) last_message ON TRUE
WHERE a.status = 'APPROVED'
  AND (a.initiator_student_id = $1::uuid OR a.partner_student_id = $1::uuid)
  AND me.university_id <> partner.university_id
  AND (
SELECT COUNT(DISTINCT d.university_id)
FROM university_agreement_decisions d
JOIN student_profiles i ON i.user_id = a.initiator_student_id
JOIN student_profiles p ON p.user_id = a.partner_student_id
WHERE d.agreement_id = a.id
  AND d.decision = 'APPROVED'
  AND d.university_id IN (i.university_id, p.university_id)
  ) = 2
ORDER BY last_message.created_at DESC NULLS LAST, a.created_at DESC
`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load conversations"})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var agreementID, partnerID, partnerName, universityName string
		var lastMessage, lastMessageAt string
		var unreadCount int64

		if err := rows.Scan(
			&agreementID,
			&partnerID,
			&partnerName,
			&universityName,
			&lastMessage,
			&lastMessageAt,
			&unreadCount,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read conversations"})
			return
		}

		items = append(items, gin.H{
			"agreement_id":    agreementID,
			"partner_user_id": partnerID,
			"partner_name":    partnerName,
			"university_name": universityName,
			"last_message":    lastMessage,
			"last_message_at": lastMessageAt,
			"unread_count":    unreadCount,
		})
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read conversations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"conversations": items})
}

func (h *Handler) ListMessages(c *gin.Context) {
	userID, ok := studentID(c)
	if !ok {
		return
	}

	agreementID, err := uuid.Parse(c.Param("agreementId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agreement ID"})
		return
	}

	if !h.approvedParticipant(c, agreementID.String(), userID) {
		return
	}

	rows, err := h.db.Query(c.Request.Context(), `
SELECT id::text, sender_user_id::text, body, created_at::text,
       (read_at IS NOT NULL)
FROM (
SELECT id, sender_user_id, body, created_at, read_at
FROM messages
WHERE agreement_id = $1::uuid
ORDER BY created_at DESC
LIMIT 100
) recent
ORDER BY created_at ASC
`, agreementID.String())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load messages"})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var id, senderID, body, createdAt string
		var isRead bool

		if err := rows.Scan(&id, &senderID, &body, &createdAt, &isRead); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read messages"})
			return
		}

		items = append(items, gin.H{
			"id":             id,
			"sender_user_id": senderID,
			"body":           body,
			"created_at":     createdAt,
			"is_read":        isRead,
			"is_mine":        senderID == userID,
		})
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": items})
}

type sendMessageRequest struct {
	Body string `json:"body" binding:"required"`
}

func (h *Handler) SendMessage(c *gin.Context) {
	userID, ok := studentID(c)
	if !ok {
		return
	}

	agreementID, err := uuid.Parse(c.Param("agreementId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agreement ID"})
		return
	}

	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message body is required"})
		return
	}

	body := strings.TrimSpace(req.Body)
	if len(body) == 0 || len(body) > 4000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message must contain between 1 and 4000 characters"})
		return
	}

	if !h.approvedParticipant(c, agreementID.String(), userID) {
		return
	}

	var id, createdAt string
	err = h.db.QueryRow(c.Request.Context(), `
INSERT INTO messages (agreement_id, sender_user_id, body)
VALUES ($1::uuid, $2::uuid, $3)
RETURNING id::text, created_at::text
`, agreementID.String(), userID, body).Scan(&id, &createdAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not send message"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": gin.H{
			"id":             id,
			"sender_user_id": userID,
			"body":           body,
			"created_at":     createdAt,
			"is_read":        false,
			"is_mine":        true,
		},
	})
}

func (h *Handler) MarkRead(c *gin.Context) {
	userID, ok := studentID(c)
	if !ok {
		return
	}

	agreementID, err := uuid.Parse(c.Param("agreementId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agreement ID"})
		return
	}

	if !h.approvedParticipant(c, agreementID.String(), userID) {
		return
	}

	result, err := h.db.Exec(c.Request.Context(), `
UPDATE messages
SET read_at = NOW()
WHERE agreement_id = $1::uuid
  AND sender_user_id <> $2::uuid
  AND read_at IS NULL
`, agreementID.String(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not mark messages as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"updated_count": result.RowsAffected(),
	})
}
