
package matching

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

func TestDiscoverReciprocalMatchingPostgres(t *testing.T) {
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
		t.Fatalf("refusing to run integration test against database %q; expected uniswap_test", databaseName)
	}

	universityA := uuid.NewString()
	universityB := uuid.NewString()

	departmentACS := uuid.NewString()
	departmentAIT := uuid.NewString()
	departmentBCS := uuid.NewString()

	requesterID := uuid.NewString()
	positiveCandidateID := uuid.NewString()
	belowThresholdID := uuid.NewString()
	wrongDepartmentID := uuid.NewString()

	userIDs := []string{
		requesterID,
		positiveCandidateID,
		belowThresholdID,
		wrongDepartmentID,
	}

	departmentIDs := []string{
		departmentACS,
		departmentAIT,
		departmentBCS,
	}

	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()

		for _, id := range userIDs {
			if _, err := pool.Exec(cleanupCtx, "DELETE FROM users WHERE id=$1", id); err != nil {
				t.Errorf("cleanup user %s: %v", id, err)
			}
		}

		for _, id := range departmentIDs {
			if _, err := pool.Exec(cleanupCtx, "DELETE FROM departments WHERE id=$1", id); err != nil {
				t.Errorf("cleanup department %s: %v", id, err)
			}
		}

		for _, id := range []string{universityA, universityB} {
			if _, err := pool.Exec(cleanupCtx, "DELETE FROM universities WHERE id=$1", id); err != nil {
				t.Errorf("cleanup university %s: %v", id, err)
			}
		}
	}()

	execFixture := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatalf("insert matching test fixture: %v", err)
		}
	}

	// Two universities. Codes must fit varchar(30).
	execFixture(`
		INSERT INTO universities (id, name, code)
		VALUES ($1, 'Matching Test University A', $2)
	`, universityA, "T"+uuid.NewString()[:8])

	execFixture(`
		INSERT INTO universities (id, name, code)
		VALUES ($1, 'Matching Test University B', $2)
	`, universityB, "T"+uuid.NewString()[:8])

	// Departments must belong to their respective universities.
	execFixture(`
		INSERT INTO departments (id, university_id, name)
		VALUES
			($1, $2, 'Computer Science'),
			($3, $2, 'Information Technology'),
			($4, $5, 'Computer Science')
	`, departmentACS, universityA,
		departmentAIT, departmentBCS, universityB)

	// Four student accounts.
	for i, id := range userIDs {
		execFixture(`
			INSERT INTO users (id, role, email, password_hash, full_name)
			VALUES ($1, 'STUDENT', $2, 'integration-test-hash', $3)
		`, id, "matching-test-"+uuid.NewString()+"@example.test",
			"Matching Test Student "+string(rune('A'+i)))
	}

	// Requesting student: CGPA 3.80, University A, Computer Science.
	execFixture(`
		INSERT INTO student_profiles
			(user_id, role, university_id, full_name, university_student_id,
			 department_id, year_of_study, semester, cgpa)
		VALUES
			($1, 'STUDENT', $2, 'Requester', $3, $4, 4, 1, 3.80)
	`, requesterID, universityA, "TEST-STUDENT-"+uuid.NewString(), departmentACS)

	// Candidate 1: CGPA exactly 2.00, with a correct reciprocal preference.
	// This must match despite the large CGPA difference.
	execFixture(`
		INSERT INTO student_profiles
			(user_id, role, university_id, full_name, university_student_id,
			 department_id, year_of_study, semester, cgpa)
		VALUES
			($1, 'STUDENT', $2, 'Eligible Candidate', $3, $4, 4, 1, 2.00)
	`, positiveCandidateID, universityB,
		"TEST-STUDENT-"+uuid.NewString(), departmentBCS)

	// Candidate 2: otherwise reciprocal, but CGPA is below 2.00.
	execFixture(`
		INSERT INTO student_profiles
			(user_id, role, university_id, full_name, university_student_id,
			 department_id, year_of_study, semester, cgpa)
		VALUES
			($1, 'STUDENT', $2, 'Below Threshold Candidate', $3, $4, 4, 1, 1.99)
	`, belowThresholdID, universityB,
		"TEST-STUDENT-"+uuid.NewString(), departmentBCS)

	// Candidate 3: CGPA is eligible, but their desired department is wrong.
	execFixture(`
		INSERT INTO student_profiles
			(user_id, role, university_id, full_name, university_student_id,
			 department_id, year_of_study, semester, cgpa)
		VALUES
			($1, 'STUDENT', $2, 'Wrong Department Candidate', $3, $4, 4, 1, 3.50)
	`, wrongDepartmentID, universityB,
		"TEST-STUDENT-"+uuid.NewString(), departmentBCS)

	// Requester's preference: University B, Computer Science, year 4, semester 1.
	execFixture(`
		INSERT INTO student_exchange_preferences
			(user_id, desired_university_id, desired_department_id,
			 desired_year_of_study, desired_semester)
		VALUES ($1, $2, $3, 4, 1)
	`, requesterID, universityB, departmentBCS)

	// Correct reciprocal preference for the eligible candidate.
	execFixture(`
		INSERT INTO student_exchange_preferences
			(user_id, desired_university_id, desired_department_id,
			 desired_year_of_study, desired_semester)
		VALUES ($1, $2, $3, 4, 1)
	`, positiveCandidateID, universityA, departmentACS)

	// Correct reciprocal preference, but the student's CGPA is too low.
	execFixture(`
		INSERT INTO student_exchange_preferences
			(user_id, desired_university_id, desired_department_id,
			 desired_year_of_study, desired_semester)
		VALUES ($1, $2, $3, 4, 1)
	`, belowThresholdID, universityA, departmentACS)

	// Candidate is in the right current department but wants the wrong
	// department at University A.
	execFixture(`
		INSERT INTO student_exchange_preferences
			(user_id, desired_university_id, desired_department_id,
			 desired_year_of_study, desired_semester)
		VALUES ($1, $2, $3, 4, 1)
	`, wrongDepartmentID, universityA, departmentAIT)

	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("authenticated_user_id", requesterID)
		c.Set("authenticated_user_role", "STUDENT")
		c.Next()
	})
	router.GET("/matches", NewHandler(pool).Discover)

	request := httptest.NewRequest(http.MethodGet, "/matches", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d: %s", response.Code, response.Body.String())
	}

	var result struct {
		Matches []struct {
			StudentID string `json:"student_id"`
		} `json:"matches"`
	}

	if err := json.NewDecoder(bytes.NewReader(response.Body.Bytes())).Decode(&result); err != nil {
		t.Fatalf("decode matching response: %v", err)
	}

	if len(result.Matches) != 1 {
		t.Fatalf("expected exactly one eligible reciprocal match, got %d: %s",
			len(result.Matches), response.Body.String())
	}

	if result.Matches[0].StudentID != positiveCandidateID {
		t.Fatalf("expected eligible candidate %s, got %s",
			positiveCandidateID, result.Matches[0].StudentID)
	}
}

func TestDiscoverRejectsNonStudent(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("authenticated_user_id", uuid.NewString())
		c.Set("authenticated_user_role", "UNIVERSITY_OFFICER")
		c.Next()
	})
	router.GET("/matches", NewHandler(nil).Discover)

	request := httptest.NewRequest(http.MethodGet, "/matches", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected HTTP 403 for non-student, got %d: %s",
			response.Code, response.Body.String())
	}
}
