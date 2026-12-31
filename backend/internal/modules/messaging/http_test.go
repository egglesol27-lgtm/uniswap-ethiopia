package messaging

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMessagingWorkflowPostgres(t *testing.T) {
	dsn := os.Getenv("UNISWAP_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("UNISWAP_TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}

	var databaseName string
	if err := pool.QueryRow(ctx, "SELECT current_database()").Scan(&databaseName); err != nil {
		t.Fatalf("identify database: %v", err)
	}
	if databaseName != "uniswap_test" {
		t.Fatalf("refusing to run against database %q; expected uniswap_test", databaseName)
	}

	universityA := uuid.NewString()
	universityB := uuid.NewString()
	universityC := uuid.NewString()

	departmentA := uuid.NewString()
	departmentB := uuid.NewString()
	departmentC := uuid.NewString()

	studentA := uuid.NewString()
	studentB := uuid.NewString()
	studentC := uuid.NewString()

	officerA := uuid.NewString()
	officerB := uuid.NewString()

	approvedAgreement := uuid.NewString()
	pendingAgreement := uuid.NewString()

	userIDs := []string{studentA, studentB, studentC, officerA, officerB}
	departmentIDs := []string{departmentA, departmentB, departmentC}
	universityIDs := []string{universityA, universityB, universityC}
	agreementIDs := []string{approvedAgreement, pendingAgreement}

	// Remove only this test's fixtures. University decisions are immutable,
	// so disable their trigger only inside this cleanup transaction.
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()

		tx, err := pool.Begin(cleanupCtx)
		if err != nil {
			t.Errorf("begin test cleanup transaction: %v", err)
			return
		}
		defer tx.Rollback(cleanupCtx)

		var cleanupDatabase string
		if err := tx.QueryRow(cleanupCtx, "SELECT current_database()").Scan(&cleanupDatabase); err != nil {
			t.Errorf("identify cleanup database: %v", err)
			return
		}
		if cleanupDatabase != "uniswap_test" {
			t.Errorf("refusing cleanup on database %q", cleanupDatabase)
			return
		}

		if _, err := tx.Exec(cleanupCtx,
			"ALTER TABLE university_agreement_decisions DISABLE TRIGGER trg_university_decisions_immutable"); err != nil {
			t.Errorf("temporarily disable test cleanup trigger: %v", err)
			return
		}

		cleanup := func(query string, args ...any) bool {
			if _, err := tx.Exec(cleanupCtx, query, args...); err != nil {
				t.Errorf("test fixture cleanup: %v", err)
				return false
			}
			return true
		}

		for _, id := range agreementIDs {
			if !cleanup("DELETE FROM exchange_agreement_decision_history WHERE agreement_id=$1", id) {
				return
			}
			if !cleanup("DELETE FROM university_agreement_decisions WHERE agreement_id=$1", id) {
				return
			}
			if !cleanup("DELETE FROM exchange_agreements WHERE id=$1", id) {
				return
			}
		}

		for _, id := range userIDs {
			if !cleanup("DELETE FROM users WHERE id=$1", id) {
				return
			}
		}
		for _, id := range departmentIDs {
			if !cleanup("DELETE FROM departments WHERE id=$1", id) {
				return
			}
		}
		for _, id := range universityIDs {
			if !cleanup("DELETE FROM universities WHERE id=$1", id) {
				return
			}
		}

		if _, err := tx.Exec(cleanupCtx,
			"ALTER TABLE university_agreement_decisions ENABLE TRIGGER trg_university_decisions_immutable"); err != nil {
			t.Errorf("re-enable university decision immutability trigger: %v", err)
			return
		}

		if err := tx.Commit(cleanupCtx); err != nil {
			t.Errorf("commit test cleanup: %v", err)
		}
	}()

	execFixture := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatalf("create messaging test fixture: %v", err)
		}
	}

	// Create universities.
	for _, item := range []struct {
		id   string
		name string
		code string
	}{
		{universityA, "Messaging Test University A", "MTA" + uuid.NewString()[:6]},
		{universityB, "Messaging Test University B", "MTB" + uuid.NewString()[:6]},
		{universityC, "Messaging Test University C", "MTC" + uuid.NewString()[:6]},
	} {
		execFixture(`
			INSERT INTO universities (id, name, code)
			VALUES ($1, $2, $3)
		`, item.id, item.name, item.code)
	}

	// Create one department for each university.
	for _, item := range []struct {
		id           string
		universityID string
		name         string
	}{
		{departmentA, universityA, "Messaging Department A"},
		{departmentB, universityB, "Messaging Department B"},
		{departmentC, universityC, "Messaging Department C"},
	} {
		execFixture(`
			INSERT INTO departments (id, university_id, name)
			VALUES ($1, $2, $3)
		`, item.id, item.universityID, item.name)
	}

	// Create student and officer accounts.
	for _, item := range []struct {
		id   string
		role string
		name string
	}{
		{studentA, "STUDENT", "Messaging Student A"},
		{studentB, "STUDENT", "Messaging Student B"},
		{studentC, "STUDENT", "Messaging Student C"},
		{officerA, "UNIVERSITY_OFFICER", "Messaging Officer A"},
		{officerB, "UNIVERSITY_OFFICER", "Messaging Officer B"},
	} {
		execFixture(`
			INSERT INTO users (id, role, email, password_hash, full_name)
			VALUES ($1, $2, $3, 'integration-test-hash', $4)
		`, item.id, item.role, "messaging-test-"+item.id+"@example.test", item.name)
	}

	// Create student profiles.
	for _, item := range []struct {
		id           string
		universityID string
		departmentID string
		name         string
	}{
		{studentA, universityA, departmentA, "Messaging Student A"},
		{studentB, universityB, departmentB, "Messaging Student B"},
		{studentC, universityC, departmentC, "Messaging Student C"},
	} {
		execFixture(`
			INSERT INTO student_profiles
				(user_id, role, university_id, full_name, university_student_id,
				 department_id, year_of_study, semester, cgpa)
			VALUES ($1, 'STUDENT', $2, $3, $4, $5, 4, 1, 3.00)
		`, item.id, item.universityID, item.name,
			"MSG-"+item.id, item.departmentID)
	}

	// Assign one officer to each participating university.
	execFixture(`
		INSERT INTO university_officers (user_id, role, university_id)
		VALUES
			($1, 'UNIVERSITY_OFFICER', $2),
			($3, 'UNIVERSITY_OFFICER', $4)
	`, officerA, universityA, officerB, universityB)

	// Fully approved exchange between students A and B.
	execFixture(`
		INSERT INTO exchange_agreements
			(id, initiator_student_id, partner_student_id,
			 initiator_decision, partner_decision, status)
		VALUES ($1, $2, $3, 'ACCEPTED', 'ACCEPTED', 'APPROVED')
	`, approvedAgreement, studentA, studentB)

	// Both participating universities have approved.
	execFixture(`
		INSERT INTO university_agreement_decisions
			(agreement_id, university_id, decision, decided_by_user_id)
		VALUES
			($1, $2, 'APPROVED', $3),
			($1, $4, 'APPROVED', $5)
	`, approvedAgreement, universityA, officerA, universityB, officerB)

	// An agreement still awaiting university decisions.
	execFixture(`
		INSERT INTO exchange_agreements
			(id, initiator_student_id, partner_student_id,
			 initiator_decision, partner_decision, status)
		VALUES ($1, $2, $3, 'ACCEPTED', 'ACCEPTED', 'PENDING_UNIVERSITY')
	`, pendingAgreement, studentA, studentC)

	gin.SetMode(gin.TestMode)
	handler := NewHandler(pool)

	// Invoke the same handler routes used by the API.
	call := func(method, path, userID, role, body string) *httptest.ResponseRecorder {
		t.Helper()

		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set("authenticated_user_id", userID)
			c.Set("authenticated_user_role", role)
			c.Next()
		})

		router.GET("/messages/conversations", handler.ListConversations)
		router.GET("/messages/conversations/:agreementId", handler.ListMessages)
		router.POST("/messages/conversations/:agreementId", handler.SendMessage)
		router.PATCH("/messages/conversations/:agreementId/read", handler.MarkRead)

		request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		request.Header.Set("Content-Type", "application/json")

		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}

	// 1. An officer cannot access student messaging.
	response := call(
		http.MethodGet,
		"/messages/conversations",
		officerA,
		"UNIVERSITY_OFFICER",
		"",
	)
	if response.Code != http.StatusForbidden {
		t.Fatalf("officer access: expected HTTP 403, got %d: %s",
			response.Code, response.Body.String())
	}

	// 2. An invalid agreement ID must be rejected.
	response = call(
		http.MethodGet,
		"/messages/conversations/not-a-uuid",
		studentA,
		"STUDENT",
		"",
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid agreement ID: expected HTTP 400, got %d: %s",
			response.Code, response.Body.String())
	}

	// 3. A participant cannot access a conversation before university approval.
	response = call(
		http.MethodGet,
		"/messages/conversations/"+pendingAgreement,
		studentA,
		"STUDENT",
		"",
	)
	if response.Code != http.StatusNotFound {
		t.Fatalf("pending agreement access: expected HTTP 404, got %d: %s",
			response.Code, response.Body.String())
	}

	// 4. A student who is not a participant cannot access the conversation.
	response = call(
		http.MethodGet,
		"/messages/conversations/"+approvedAgreement,
		studentC,
		"STUDENT",
		"",
	)
	if response.Code != http.StatusNotFound {
		t.Fatalf("non-participant access: expected HTTP 404, got %d: %s",
			response.Code, response.Body.String())
	}

	// 5. Empty and oversized messages must be rejected.
	response = call(
		http.MethodPost,
		"/messages/conversations/"+approvedAgreement,
		studentA,
		"STUDENT",
		`{"body":"   "}`,
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("empty message: expected HTTP 400, got %d: %s",
			response.Code, response.Body.String())
	}

	largeBody, err := json.Marshal(map[string]string{
		"body": string(bytes.Repeat([]byte("x"), 4001)),
	})
	if err != nil {
		t.Fatalf("encode oversized message: %v", err)
	}

	response = call(
		http.MethodPost,
		"/messages/conversations/"+approvedAgreement,
		studentA,
		"STUDENT",
		string(largeBody),
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("oversized message: expected HTTP 400, got %d: %s",
			response.Code, response.Body.String())
	}

	// 6. A valid message is accepted and surrounding whitespace is trimmed.
	response = call(
		http.MethodPost,
		"/messages/conversations/"+approvedAgreement,
		studentA,
		"STUDENT",
		`{"body":"  Hello from Student A  "}`,
	)
	if response.Code != http.StatusCreated {
		t.Fatalf("send message: expected HTTP 201, got %d: %s",
			response.Code, response.Body.String())
	}

	var sentResult struct {
		Message struct {
			ID           string `json:"id"`
			SenderUserID string `json:"sender_user_id"`
			Body         string `json:"body"`
			IsRead       bool   `json:"is_read"`
			IsMine       bool   `json:"is_mine"`
		} `json:"message"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &sentResult); err != nil {
		t.Fatalf("decode sent message: %v", err)
	}
	if sentResult.Message.ID == "" {
		t.Fatal("expected sent message to have an ID")
	}
	if sentResult.Message.SenderUserID != studentA {
		t.Fatalf("expected sender %s, got %s",
			studentA, sentResult.Message.SenderUserID)
	}
	if sentResult.Message.Body != "Hello from Student A" {
		t.Fatalf("expected trimmed message body, got %q", sentResult.Message.Body)
	}
	if sentResult.Message.IsRead {
		t.Fatal("newly sent message must not be read")
	}
	if !sentResult.Message.IsMine {
		t.Fatal("sent message must have is_mine=true")
	}

	// Add a reply from Student B with a later timestamp.
	execFixture(`
		INSERT INTO messages (agreement_id, sender_user_id, body, created_at)
		VALUES ($1, $2, 'Reply from Student B', NOW() + INTERVAL '1 second')
	`, approvedAgreement, studentB)

	// 7. ListMessages returns messages in chronological order.
	response = call(
		http.MethodGet,
		"/messages/conversations/"+approvedAgreement,
		studentA,
		"STUDENT",
		"",
	)
	if response.Code != http.StatusOK {
		t.Fatalf("list messages: expected HTTP 200, got %d: %s",
			response.Code, response.Body.String())
	}

	var messagesResult struct {
		Messages []struct {
			SenderUserID string `json:"sender_user_id"`
			Body         string `json:"body"`
			IsRead       bool   `json:"is_read"`
			IsMine       bool   `json:"is_mine"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &messagesResult); err != nil {
		t.Fatalf("decode messages response: %v", err)
	}
	if len(messagesResult.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(messagesResult.Messages))
	}
	if messagesResult.Messages[0].Body != "Hello from Student A" {
		t.Fatalf("expected first message from Student A, got %q",
			messagesResult.Messages[0].Body)
	}
	if !messagesResult.Messages[0].IsMine {
		t.Fatal("first message should have is_mine=true for Student A")
	}
	if messagesResult.Messages[1].Body != "Reply from Student B" {
		t.Fatalf("expected second message from Student B, got %q",
			messagesResult.Messages[1].Body)
	}
	if messagesResult.Messages[1].IsMine {
		t.Fatal("second message should have is_mine=false for Student A")
	}
	if messagesResult.Messages[1].IsRead {
		t.Fatal("Student B's reply should initially be unread")
	}

	// 8. ListConversations returns the approved exchange and unread count.
	response = call(
		http.MethodGet,
		"/messages/conversations",
		studentA,
		"STUDENT",
		"",
	)
	if response.Code != http.StatusOK {
		t.Fatalf("list conversations: expected HTTP 200, got %d: %s",
			response.Code, response.Body.String())
	}

	var conversationsResult struct {
		Conversations []struct {
			AgreementID string `json:"agreement_id"`
			PartnerID   string `json:"partner_user_id"`
			PartnerName string `json:"partner_name"`
			University  string `json:"university_name"`
			LastMessage string `json:"last_message"`
			UnreadCount int64  `json:"unread_count"`
		} `json:"conversations"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &conversationsResult); err != nil {
		t.Fatalf("decode conversations response: %v", err)
	}
	if len(conversationsResult.Conversations) != 1 {
		t.Fatalf("expected 1 approved conversation, got %d",
			len(conversationsResult.Conversations))
	}

	conversation := conversationsResult.Conversations[0]
	if conversation.AgreementID != approvedAgreement {
		t.Fatalf("unexpected agreement ID: %s", conversation.AgreementID)
	}
	if conversation.PartnerID != studentB {
		t.Fatalf("expected partner %s, got %s", studentB, conversation.PartnerID)
	}
	if conversation.PartnerName != "Messaging Student B" {
		t.Fatalf("unexpected partner name: %q", conversation.PartnerName)
	}
	if conversation.University != "Messaging Test University B" {
		t.Fatalf("unexpected partner university: %q", conversation.University)
	}
	if conversation.LastMessage != "Reply from Student B" {
		t.Fatalf("unexpected last message: %q", conversation.LastMessage)
	}
	if conversation.UnreadCount != 1 {
		t.Fatalf("expected unread count 1, got %d", conversation.UnreadCount)
	}

	// 9. MarkRead updates only unread messages sent by the other participant.
	response = call(
		http.MethodPatch,
		"/messages/conversations/"+approvedAgreement+"/read",
		studentA,
		"STUDENT",
		"",
	)
	if response.Code != http.StatusOK {
		t.Fatalf("mark messages read: expected HTTP 200, got %d: %s",
			response.Code, response.Body.String())
	}

	var readResult struct {
		UpdatedCount int64 `json:"updated_count"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &readResult); err != nil {
		t.Fatalf("decode mark-read response: %v", err)
	}
	if readResult.UpdatedCount != 1 {
		t.Fatalf("expected 1 updated message, got %d", readResult.UpdatedCount)
	}

	// Repeating MarkRead must not update already-read messages.
	response = call(
		http.MethodPatch,
		"/messages/conversations/"+approvedAgreement+"/read",
		studentA,
		"STUDENT",
		"",
	)
	if response.Code != http.StatusOK {
		t.Fatalf("repeat mark-read: expected HTTP 200, got %d: %s",
			response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &readResult); err != nil {
		t.Fatalf("decode repeated mark-read response: %v", err)
	}
	if readResult.UpdatedCount != 0 {
		t.Fatalf("expected 0 updated messages on second read, got %d",
			readResult.UpdatedCount)
	}

	// 10. Confirm Student B's reply is now read.
	var readAt *time.Time
	if err := pool.QueryRow(ctx, `
		SELECT read_at
		FROM messages
		WHERE agreement_id=$1 AND sender_user_id=$2
	`, approvedAgreement, studentB).Scan(&readAt); err != nil {
		t.Fatalf("read message read_at: %v", err)
	}
	if readAt == nil {
		t.Fatal("expected Student B's message to have a read timestamp")
	}

	// 11. A student cannot send a message to an exchange they do not belong to.
	response = call(
		http.MethodPost,
		"/messages/conversations/"+approvedAgreement,
		studentC,
		"STUDENT",
		`{"body":"Unauthorized message"}`,
	)
	if response.Code != http.StatusNotFound {
		t.Fatalf("non-participant send: expected HTTP 404, got %d: %s",
			response.Code, response.Body.String())
	}
}
