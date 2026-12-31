package agreements

import (
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct{ db *pgxpool.Pool }

func NewHandler(db *pgxpool.Pool) *Handler { return &Handler{db: db} }

func studentID(c *gin.Context) (string, bool) {
	id, _ := c.Get("authenticated_user_id")
	role, _ := c.Get("authenticated_user_role")
	value, ok := id.(string)
	if role != "STUDENT" || !ok || value == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "student access required"})
		return "", false
	}
	return value, true
}

type createRequest struct {
	PartnerStudentID string `json:"partner_student_id" binding:"required"`
}

func (h *Handler) Create(c *gin.Context) {
	me, ok := studentID(c)
	if !ok {
		return
	}
	var req createRequest
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "partner_student_id is required"})
		return
	}
	partner, err := uuid.Parse(req.PartnerStudentID)
	if err != nil || partner.String() == me {
		c.JSON(400, gin.H{"error": "invalid partner student"})
		return
	}
	ctx := c.Request.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to create agreement"})
		return
	}
	defer tx.Rollback(ctx)
	ids := []string{me, partner.String()}
	sort.Strings(ids)
	for _, id := range ids {
		if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, id); err != nil {
			c.JSON(500, gin.H{"error": "unable to create agreement"})
			return
		}
	}
	var compatible bool
	err = tx.QueryRow(ctx, `
 SELECT EXISTS (
  SELECT 1 FROM student_profiles a
  JOIN student_exchange_preferences ap ON ap.user_id=a.user_id AND ap.is_active
  JOIN student_profiles b ON b.user_id=$2
  JOIN student_exchange_preferences bp ON bp.user_id=b.user_id AND bp.is_active
  WHERE a.user_id=$1 AND a.university_id<>b.university_id AND a.cgpa>=2.00 AND b.cgpa>=2.00 AND ap.desired_university_id=b.university_id
   AND ap.desired_department_id=b.department_id
   AND ap.desired_year_of_study=b.year_of_study AND ap.desired_semester=b.semester

   AND bp.desired_university_id=a.university_id
   AND bp.desired_department_id=a.department_id
   AND bp.desired_year_of_study=a.year_of_study AND bp.desired_semester=a.semester

 )`, me, partner.String()).Scan(&compatible)
	if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to verify reciprocal match"})
        return
    }
    if !compatible {
        c.JSON(http.StatusBadRequest, gin.H{"error": "students do not have an active reciprocal match"})
        return
    }
	var conflict bool
	err = tx.QueryRow(ctx, `
 SELECT EXISTS(SELECT 1 FROM exchange_agreements
 WHERE status IN ('PENDING_STUDENT','PENDING_UNIVERSITY')
 AND (initiator_student_id IN ($1,$2) OR partner_student_id IN ($1,$2)))`,
		me, partner.String()).Scan(&conflict)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to check existing agreements"})
		return
	}
	if conflict {
		c.JSON(409, gin.H{"error": "one of the students already has an active agreement"})
		return
	}
	var agreementID string
	err = tx.QueryRow(ctx, `
 INSERT INTO exchange_agreements(initiator_student_id,partner_student_id)
 VALUES($1,$2) RETURNING id`, me, partner.String()).Scan(&agreementID)
	if err != nil {
		c.JSON(409, gin.H{"error": "an agreement already exists for these students"})
		return
	}
	_, err = tx.Exec(ctx, `INSERT INTO exchange_agreement_decision_history(agreement_id,student_id,decision) VALUES($1,$2,'ACCEPTED')`, agreementID, me)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to record agreement"})
		return
	}
	_, err = tx.Exec(ctx, `INSERT INTO notifications(recipient_user_id, agreement_id, type, title, message) VALUES($1, $2, 'INVITATION_RECEIVED', 'New exchange invitation', 'A student has invited you to an exchange. Open Exchange Agreements to respond.')`, partner.String(), agreementID)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to create invitation notification"})
		return
	}
	if err = tx.Commit(ctx); err != nil {
		c.JSON(500, gin.H{"error": "unable to save agreement"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"agreement_id": agreementID, "status": "PENDING_STUDENT", "message": "Agreement invitation sent; partner decision required"})
}

func (h *Handler) List(c *gin.Context) {
	me, ok := studentID(c)
	if !ok {
		return
	}
	rows, err := h.db.Query(c.Request.Context(), `
 SELECT a.id,a.status,a.initiator_decision,a.partner_decision,
  a.created_at, i.full_name,p.full_name,
  a.initiator_student_id,a.partner_student_id
 FROM exchange_agreements a
 JOIN student_profiles i ON i.user_id=a.initiator_student_id
 JOIN student_profiles p ON p.user_id=a.partner_student_id
 WHERE a.initiator_student_id=$1 OR a.partner_student_id=$1
 ORDER BY a.created_at DESC`, me)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to load agreements"})
		return
	}
	defer rows.Close()
	results := make([]gin.H, 0)
	for rows.Next() {
		var id, status, initiatorDecision, partnerDecision, initiatorName, partnerName, initiatorID, partnerID string
		var createdAt interface{}
		if rows.Scan(&id, &status, &initiatorDecision, &partnerDecision, &createdAt, &initiatorName, &partnerName, &initiatorID, &partnerID) != nil {
			c.JSON(500, gin.H{"error": "unable to read agreements"})
			return
		}
		results = append(results, gin.H{"agreement_id": id, "status": status, "initiator_decision": initiatorDecision, "partner_decision": partnerDecision, "created_at": createdAt, "initiator_name": initiatorName, "partner_name": partnerName, "initiator_student_id": initiatorID, "partner_student_id": partnerID, "my_decision_pending": partnerID == me && partnerDecision == "PENDING"})
	}
	if rows.Err() != nil {
		c.JSON(500, gin.H{"error": "unable to read agreements"})
		return
	}
	c.JSON(200, gin.H{"agreements": results})
}

type decisionRequest struct {
	Decision string `json:"decision" binding:"required"`
	Reason   string `json:"reason"`
}

func (h *Handler) Decide(c *gin.Context) {
	me, ok := studentID(c)
	if !ok {
		return
	}
	agreementID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid agreement ID"})
		return
	}
	var req decisionRequest
	if c.ShouldBindJSON(&req) != nil || (req.Decision != "ACCEPT" && req.Decision != "DECLINE") || len(req.Reason) > 1000 {
		c.JSON(400, gin.H{"error": "decision must be ACCEPT or DECLINE; reason must be at most 1000 characters"})
		return
	}
	decision, status := "ACCEPTED", "PENDING_UNIVERSITY"
	if req.Decision == "DECLINE" {
		decision, status = "DECLINED", "REJECTED"
	}
	ctx := c.Request.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to record decision"})
		return
	}
	defer tx.Rollback(ctx)
	var initiatorStudentID, partnerDecision string
	err = tx.QueryRow(ctx, `SELECT initiator_student_id::text, partner_decision FROM exchange_agreements WHERE id=$1 AND partner_student_id=$2 FOR UPDATE`, agreementID.String(), me).Scan(&initiatorStudentID, &partnerDecision)
	if err == pgx.ErrNoRows {
		c.JSON(404, gin.H{"error": "agreement not found or you are not its invited partner"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to load agreement"})
		return
	}
	if partnerDecision != "PENDING" {
		c.JSON(409, gin.H{"error": "your decision has already been recorded"})
		return
	}
	_, err = tx.Exec(ctx, `UPDATE exchange_agreements SET partner_decision=$2,status=$3,updated_at=NOW() WHERE id=$1`, agreementID.String(), decision, status)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to update agreement"})
		return
	}
	_, err = tx.Exec(ctx, `INSERT INTO exchange_agreement_decision_history(agreement_id,student_id,decision,reason) VALUES($1,$2,$3,NULLIF($4,''))`, agreementID.String(), me, decision, req.Reason)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to record decision history"})
		return
	}
	notificationType, notificationTitle, notificationMessage := "INVITATION_ACCEPTED", "Exchange invitation accepted", "The student you invited accepted. Your exchange is awaiting university review."
	if decision == "DECLINED" {
		notificationType, notificationTitle, notificationMessage = "INVITATION_DECLINED", "Exchange invitation declined", "The student you invited declined the exchange invitation."
	}
	_, err = tx.Exec(ctx, `INSERT INTO notifications(recipient_user_id, agreement_id, type, title, message) VALUES($1, $2, $3, $4, $5)`, initiatorStudentID, agreementID.String(), notificationType, notificationTitle, notificationMessage)
	if err != nil {
		c.JSON(500, gin.H{"error": "unable to create decision notification"})
		return
	}
	if err = tx.Commit(ctx); err != nil {
		c.JSON(500, gin.H{"error": "unable to save decision"})
		return
	}
	c.JSON(200, gin.H{"agreement_id": agreementID.String(), "status": status, "decision": decision})
}
