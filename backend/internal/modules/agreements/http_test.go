package agreements

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAgreementDecisionWorkflowPostgres(t *testing.T) {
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

	studentA1 := uuid.NewString()
	studentB1 := uuid.NewString()
	studentA2 := uuid.NewString()
	studentB2 := uuid.NewString()

	officerA := uuid.NewString()
	officerB := uuid.NewString()
	officerC := uuid.NewString()

	agreementApproval := uuid.NewString()
	agreementRejection := uuid.NewString()

	userIDs := []string{
		studentA1, studentB1, studentA2, studentB2,
		officerA, officerB, officerC,
	}
	departmentIDs := []string{departmentA, departmentB, departmentC}
	universityIDs := []string{universityA, universityB, universityC}
	agreementIDs := []string{agreementApproval, agreementRejection}

	// Clean up only this test's fixtures.
	// The immutable-decision trigger is disabled only inside this transaction.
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
			if !cleanup("DELETE FROM notifications WHERE agreement_id=$1", id) {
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
			t.Errorf("commit test cleanup transaction: %v", err)
		}
	}()

	execFixture := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatalf("create agreement test fixture: %v", err)
		}
	}

	// Create three universities and one department in each.
	for i, item := range []struct {
		id   string
		name string
	}{
		{universityA, "Agreement Test University A"},
		{universityB, "Agreement Test University B"},
		{universityC, "Agreement Test University C"},
	} {
		execFixture(`
			INSERT INTO universities (id, name, code)
			VALUES ($1, $2, $3)
		`, item.id, item.name, fmt.Sprintf("AGT%d%s", i, uuid.NewString()[:6]))
	}

	for _, item := range []struct {
		id           string
		universityID string
		name         string
	}{
		{departmentA, universityA, "Agreement Test Department A"},
		{departmentB, universityB, "Agreement Test Department B"},
		{departmentC, universityC, "Agreement Test Department C"},
	} {
		execFixture(`
			INSERT INTO departments (id, university_id, name)
			VALUES ($1, $2, $3)
		`, item.id, item.universityID, item.name)
	}

	// Create four students and three university officers.
	users := []struct {
		id   string
		role string
		name string
	}{
		{studentA1, "STUDENT", "Agreement Student A1"},
		{studentB1, "STUDENT", "Agreement Student B1"},
		{studentA2, "STUDENT", "Agreement Student A2"},
		{studentB2, "STUDENT", "Agreement Student B2"},
		{officerA, "UNIVERSITY_OFFICER", "Agreement Officer A"},
		{officerB, "UNIVERSITY_OFFICER", "Agreement Officer B"},
		{officerC, "UNIVERSITY_OFFICER", "Agreement Officer C"},
	}

	for _, user := range users {
		execFixture(`
			INSERT INTO users (id, role, email, password_hash, full_name)
			VALUES ($1, $2, $3, 'integration-test-hash', $4)
		`, user.id, user.role, "agreement-test-"+user.id+"@example.test", user.name)
	}

	// Student profiles are required by exchange_agreements foreign keys.
	for _, student := range []struct {
		id           string
		universityID string
		departmentID string
		name         string
	}{
		{studentA1, universityA, departmentA, "Agreement Student A1"},
		{studentB1, universityB, departmentB, "Agreement Student B1"},
		{studentA2, universityA, departmentA, "Agreement Student A2"},
		{studentB2, universityB, departmentB, "Agreement Student B2"},
	} {
		execFixture(`
			INSERT INTO student_profiles
				(user_id, role, university_id, full_name, university_student_id,
				 department_id, year_of_study, semester, cgpa)
			VALUES ($1, 'STUDENT', $2, $3, $4, $5, 4, 1, 3.00)
		`, student.id, student.universityID, student.name,
			"AGREEMENT-"+student.id, student.departmentID)
	}

	// Assign one officer to each university.
	for _, officer := range []struct {
		userID       string
		universityID string
	}{
		{officerA, universityA},
		{officerB, universityB},
		{officerC, universityC},
	} {
		execFixture(`
			INSERT INTO university_officers (user_id, role, university_id)
			VALUES ($1, 'UNIVERSITY_OFFICER', $2)
		`, officer.userID, officer.universityID)
	}

	// Agreement 1: waiting for the invited student's decision.
	execFixture(`
		INSERT INTO exchange_agreements
			(id, initiator_student_id, partner_student_id,
			 initiator_decision, partner_decision, status)
		VALUES ($1, $2, $3, 'ACCEPTED', 'PENDING', 'PENDING_STUDENT')
	`, agreementApproval, studentA1, studentB1)

	// Agreement 2: both students have accepted; awaiting universities.
	execFixture(`
		INSERT INTO exchange_agreements
			(id, initiator_student_id, partner_student_id,
			 initiator_decision, partner_decision, status)
		VALUES ($1, $2, $3, 'ACCEPTED', 'ACCEPTED', 'PENDING_UNIVERSITY')
	`, agreementRejection, studentA2, studentB2)

	gin.SetMode(gin.TestMode)
	handler := NewHandler(pool)

	call := func(route string, method string, path string, userID string, role string, body string) *httptest.ResponseRecorder {
		t.Helper()

		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set("authenticated_user_id", userID)
			c.Set("authenticated_user_role", role)
			c.Next()
		})
		router.Handle(method, route, func(c *gin.Context) {
			if route == "/agreements/:id/decision" {
				handler.Decide(c)
			} else {
				handler.UniversityDecide(c)
			}
		})

		request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}

	readStatus := func(agreementID string) string {
		t.Helper()
		var status string
		if err := pool.QueryRow(ctx,
			"SELECT status::text FROM exchange_agreements WHERE id=$1", agreementID,
		).Scan(&status); err != nil {
			t.Fatalf("read agreement status: %v", err)
		}
		return status
	}

	// 1. Invited student accepts: agreement must enter university review.
	response := call(
		"/agreements/:id/decision",
		http.MethodPost,
		"/agreements/"+agreementApproval+"/decision",
		studentB1,
		"STUDENT",
		`{"decision":"ACCEPT"}`,
	)
	if response.Code != http.StatusOK {
		t.Fatalf("student acceptance: expected HTTP 200, got %d: %s", response.Code, response.Body.String())
	}

	// Verify the actual student acceptance response.
	var studentResult struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &studentResult); err != nil {
		t.Fatalf("decode student decision response: %v", err)
	}
	if studentResult.Status != "PENDING_UNIVERSITY" {
		t.Fatalf("expected response status PENDING_UNIVERSITY, got %q", studentResult.Status)
	}

	if got := readStatus(agreementApproval); got != "PENDING_UNIVERSITY" {
		t.Fatalf("after student acceptance: expected PENDING_UNIVERSITY, got %s", got)
	}

	// 2. First university approves: agreement must remain pending.
	response = call(
		"/university/agreements/:id/decision",
		http.MethodPost,
		"/university/agreements/"+agreementApproval+"/decision",
		officerA,
		"UNIVERSITY_OFFICER",
		`{"decision":"APPROVE"}`,
	)
	if response.Code != http.StatusOK {
		t.Fatalf("first university approval: expected HTTP 200, got %d: %s", response.Code, response.Body.String())
	}
	if got := readStatus(agreementApproval); got != "PENDING_UNIVERSITY" {
		t.Fatalf("after first approval: expected PENDING_UNIVERSITY, got %s", got)
	}

	// 3. Second university approves: agreement must become approved.
	response = call(
		"/university/agreements/:id/decision",
		http.MethodPost,
		"/university/agreements/"+agreementApproval+"/decision",
		officerB,
		"UNIVERSITY_OFFICER",
		`{"decision":"APPROVE"}`,
	)
	if response.Code != http.StatusOK {
		t.Fatalf("second university approval: expected HTTP 200, got %d: %s", response.Code, response.Body.String())
	}
	if got := readStatus(agreementApproval); got != "APPROVED" {
		t.Fatalf("after second approval: expected APPROVED, got %s", got)
	}

	// 4. An officer from an unrelated university must be rejected.
	response = call(
		"/university/agreements/:id/decision",
		http.MethodPost,
		"/university/agreements/"+agreementApproval+"/decision",
		officerC,
		"UNIVERSITY_OFFICER",
		`{"decision":"APPROVE"}`,
	)
	if response.Code != http.StatusForbidden {
		t.Fatalf("unassigned university officer: expected HTTP 403, got %d: %s", response.Code, response.Body.String())
	}

	// 5. A university rejection must reject the agreement.
	response = call(
		"/university/agreements/:id/decision",
		http.MethodPost,
		"/university/agreements/"+agreementRejection+"/decision",
		officerA,
		"UNIVERSITY_OFFICER",
		`{"decision":"REJECT","reason":"The exchange does not meet university requirements."}`,
	)
	if response.Code != http.StatusOK {
		t.Fatalf("university rejection: expected HTTP 200, got %d: %s", response.Code, response.Body.String())
	}
	if got := readStatus(agreementRejection); got != "REJECTED" {
		t.Fatalf("after university rejection: expected REJECTED, got %s", got)
	}

	// 6. The other university cannot approve an already rejected agreement.
	response = call(
		"/university/agreements/:id/decision",
		http.MethodPost,
		"/university/agreements/"+agreementRejection+"/decision",
		officerB,
		"UNIVERSITY_OFFICER",
		`{"decision":"APPROVE"}`,
	)
	if response.Code != http.StatusConflict {
		t.Fatalf("decision after rejection: expected HTTP 409, got %d: %s", response.Code, response.Body.String())
	}

	// Verify the rejection reason was stored.
	var reason string
	if err := pool.QueryRow(ctx, `
		SELECT reason FROM university_agreement_decisions
		WHERE agreement_id=$1 AND university_id=$2
	`, agreementRejection, universityA).Scan(&reason); err != nil {
		t.Fatalf("read rejection reason: %v", err)
	}
	if reason != "The exchange does not meet university requirements." {
		t.Fatalf("unexpected stored rejection reason: %q", reason)
	}

	// Verify the two approvals were recorded for the approved agreement.
	var approvalCount int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM university_agreement_decisions
		WHERE agreement_id=$1 AND decision='APPROVED'
	`, agreementApproval).Scan(&approvalCount); err != nil {
		t.Fatalf("count university approvals: %v", err)
	}
	if approvalCount != 2 {
		t.Fatalf("expected two university approvals, got %d", approvalCount)
	}
}
