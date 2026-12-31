package agreements

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func universityOfficer(c *gin.Context) (string, bool) {
	id, _ := c.Get("authenticated_user_id")
	role, _ := c.Get("authenticated_user_role")
	userID, ok := id.(string)
	if role != "UNIVERSITY_OFFICER" || !ok || userID == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "university officer access required"})
		return "", false
	}
	return userID, true
}

func (h *Handler) UniversityList(c *gin.Context) {
	me, ok := universityOfficer(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	var universityID string
	err := h.db.QueryRow(ctx,
		`SELECT university_id::text FROM university_officers WHERE user_id=$1`, me,
	).Scan(&universityID)
	if err == pgx.ErrNoRows {
		c.JSON(http.StatusForbidden, gin.H{"error": "university officer assignment not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to verify university officer assignment"})
		return
	}

	rows, err := h.db.Query(ctx, `
        SELECT a.id::text, a.status::text, a.created_at,
               ip.full_name, pp.full_name,
               iu.name, pu.name,
               COALESCE(myd.decision::text,'PENDING'),
               COALESCE(od.decision::text,'PENDING')
        FROM exchange_agreements a
        JOIN student_profiles ip ON ip.user_id=a.initiator_student_id
        JOIN student_profiles pp ON pp.user_id=a.partner_student_id
        JOIN universities iu ON iu.id=ip.university_id
        JOIN universities pu ON pu.id=pp.university_id
        LEFT JOIN university_agreement_decisions myd
          ON myd.agreement_id=a.id AND myd.university_id=$1
        LEFT JOIN university_agreement_decisions od
          ON od.agreement_id=a.id AND od.university_id<>$1
        WHERE (ip.university_id=$1 OR pp.university_id=$1)
          AND a.status IN ('PENDING_UNIVERSITY','APPROVED','REJECTED')
        ORDER BY a.created_at DESC
    `, universityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load university agreements"})
		return
	}
	defer rows.Close()

	results := make([]gin.H, 0)
	for rows.Next() {
		var id, status, initiator, partner, initiatorUniversity, partnerUniversity, myDecision, otherDecision string
		var createdAt time.Time
		if err := rows.Scan(&id, &status, &createdAt, &initiator, &partner,
			&initiatorUniversity, &partnerUniversity, &myDecision, &otherDecision); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read university agreements"})
			return
		}
		results = append(results, gin.H{
			"agreement_id":              id,
			"status":                    status,
			"created_at":                createdAt,
			"initiator_name":            initiator,
			"partner_name":              partner,
			"initiator_university":      initiatorUniversity,
			"partner_university":        partnerUniversity,
			"my_university_decision":    myDecision,
			"other_university_decision": otherDecision,
			"can_decide":                status == "PENDING_UNIVERSITY" && myDecision == "PENDING",
		})
	}
	if rows.Err() != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read university agreements"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"agreements": results})
}

type universityDecisionRequest struct {
	Decision string `json:"decision" binding:"required"`
	Reason   string `json:"reason"`
}

func (h *Handler) UniversityDecide(c *gin.Context) {
	me, ok := universityOfficer(c)
	if !ok {
		return
	}

	agreementID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agreement ID"})
		return
	}

	var req universityDecisionRequest
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "decision is required"})
		return
	}
	req.Decision = strings.ToUpper(strings.TrimSpace(req.Decision))
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Decision != "APPROVE" && req.Decision != "REJECT" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "decision must be APPROVE or REJECT"})
		return
	}
	if len(req.Reason) > 1000 || (req.Decision == "REJECT" && len(req.Reason) < 10) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rejection reason must contain 10-1000 characters"})
		return
	}

	ctx := c.Request.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to start decision"})
		return
	}
	defer tx.Rollback(ctx)

	var universityID, status, initiatorUniversity, partnerUniversity, initiatorStudentID, partnerStudentID string
	err = tx.QueryRow(ctx, `
        SELECT uo.university_id::text, a.status::text,
               ip.university_id::text, pp.university_id::text,
               a.initiator_student_id::text, a.partner_student_id::text
        FROM university_officers uo
        JOIN exchange_agreements a ON a.id=$2
        JOIN student_profiles ip ON ip.user_id=a.initiator_student_id
        JOIN student_profiles pp ON pp.user_id=a.partner_student_id
        WHERE uo.user_id=$1
        FOR UPDATE OF a
    `, me, agreementID.String()).Scan(&universityID, &status, &initiatorUniversity, &partnerUniversity, &initiatorStudentID, &partnerStudentID)
	if err == pgx.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "agreement or officer assignment not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load agreement"})
		return
	}
	if universityID != initiatorUniversity && universityID != partnerUniversity {
		c.JSON(http.StatusForbidden, gin.H{"error": "you cannot decide for either university in this agreement"})
		return
	}
	if status != "PENDING_UNIVERSITY" {
		c.JSON(http.StatusConflict, gin.H{"error": "agreement is not awaiting university decisions"})
		return
	}

	decision := "APPROVED"
	if req.Decision == "REJECT" {
		decision = "REJECTED"
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO university_agreement_decisions
            (agreement_id, university_id, decision, reason, decided_by_user_id)
        VALUES ($1,$2,$3::university_agreement_decision,NULLIF($4,''),$5)
    `, agreementID.String(), universityID, decision, req.Reason, me)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "your university has already decided"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to record university decision"})
		return
	}
	var approvedCount, rejectedCount int
	err = tx.QueryRow(ctx, `
        SELECT COUNT(*) FILTER (WHERE decision='APPROVED'),
               COUNT(*) FILTER (WHERE decision='REJECTED')
        FROM university_agreement_decisions
        WHERE agreement_id=$1
    `, agreementID.String()).Scan(&approvedCount, &rejectedCount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to calculate agreement outcome"})
		return
	}

	newStatus := "PENDING_UNIVERSITY"
	if rejectedCount > 0 {
		newStatus = "REJECTED"
	} else if approvedCount == 2 {
		newStatus = "APPROVED"
	}

	_, err = tx.Exec(ctx,
		`UPDATE exchange_agreements SET status=$2, updated_at=NOW() WHERE id=$1`,
		agreementID.String(), newStatus,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to update agreement status"})
		return
	}
	notificationType, notificationTitle, notificationMessage := "UNIVERSITY_APPROVED", "University approved exchange", "One university has approved your exchange. The other university's decision is still pending."
	if newStatus == "APPROVED" {
		notificationType, notificationTitle, notificationMessage = "EXCHANGE_APPROVED", "Exchange approved", "Both universities have approved your exchange."
	} else if newStatus == "REJECTED" {
		notificationType, notificationTitle, notificationMessage = "EXCHANGE_REJECTED", "Exchange rejected", "A university has rejected your exchange request."
	}
	for _, recipientID := range []string{initiatorStudentID, partnerStudentID} {
		_, err = tx.Exec(ctx, `INSERT INTO notifications(recipient_user_id, agreement_id, type, title, message) VALUES($1, $2, $3, $4, $5)`, recipientID, agreementID.String(), notificationType, notificationTitle, notificationMessage)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create university decision notification"})
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to save university decision"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"agreement_id":         agreementID.String(),
		"university_decision":  decision,
		"status":               newStatus,
		"university_approvals": approvedCount,
		"message":              "university decision recorded",
	})
}
