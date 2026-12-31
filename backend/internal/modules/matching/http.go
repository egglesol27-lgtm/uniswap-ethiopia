package matching

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"time"
)

type Handler struct{ db *pgxpool.Pool }

func NewHandler(db *pgxpool.Pool) *Handler { return &Handler{db: db} }
func (h *Handler) Discover(c *gin.Context) {
	handlerStarted := time.Now()
	var poolAcquireDuration time.Duration
	var queryCallDuration time.Duration
	var rowProcessingStarted time.Time
	matchesCount := 0

	defer func() {
		totalDuration := time.Since(handlerStarted)
		if totalDuration >= 100*time.Millisecond {
			rowProcessingDuration := time.Duration(0)
			if !rowProcessingStarted.IsZero() {
				rowProcessingDuration = time.Since(rowProcessingStarted)
			}
			log.Printf("matching_slow_request total=%s pool_acquire=%s sql_query=%s row_processing=%s matches=%d status=%d",
				totalDuration, poolAcquireDuration, queryCallDuration, rowProcessingDuration, matchesCount, c.Writer.Status())
		}
	}()
	id, _ := c.Get("authenticated_user_id")
	role, _ := c.Get("authenticated_user_role")
	userID, ok := id.(string)
	if role != "STUDENT" || !ok || userID == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "student access required"})
		return
	}
	poolStarted := time.Now()
	conn, err := h.db.Acquire(c.Request.Context())
	poolAcquireDuration = time.Since(poolStarted)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to find matches"})
		return
	}
	defer conn.Release()
	queryStarted := time.Now()
	rows, err := conn.Query(c.Request.Context(), `
 WITH top_matches AS MATERIALIZED (
     SELECT s.user_id,s.full_name,s.university_id,s.department_id,
            s.year_of_study,s.semester,s.cgpa
     FROM student_profiles me
     JOIN student_exchange_preferences mine ON mine.user_id=me.user_id AND mine.is_active
     JOIN student_profiles s ON s.university_id=mine.desired_university_id
     JOIN student_exchange_preferences theirs ON theirs.user_id=s.user_id AND theirs.is_active
     WHERE me.user_id=$1 AND s.user_id<>me.user_id
       AND mine.desired_university_id<>me.university_id
       AND me.cgpa>=2.00 AND s.cgpa>=2.00
       AND s.department_id=mine.desired_department_id
       AND s.year_of_study=mine.desired_year_of_study
       AND s.semester=mine.desired_semester
       AND theirs.desired_university_id=me.university_id
       AND theirs.desired_department_id=me.department_id
       AND theirs.desired_year_of_study=me.year_of_study
       AND theirs.desired_semester=me.semester
     ORDER BY s.cgpa DESC
     LIMIT 50
 )
 SELECT tm.user_id,tm.full_name,u.name,d.name,
        tm.year_of_study,tm.semester,tm.cgpa
 FROM top_matches tm
 JOIN universities u ON u.id=tm.university_id
 JOIN departments d ON d.id=tm.department_id
 ORDER BY tm.cgpa DESC`, userID)
	queryCallDuration = time.Since(queryStarted)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to find matches"})
		return
	}
	defer rows.Close()
	rowProcessingStarted = time.Now()
	results := make([]gin.H, 0)
	for rows.Next() {
		var uid, name, university, department string
		var year, semester int16
		var cgpa float64
		if rows.Scan(&uid, &name, &university, &department, &year, &semester, &cgpa) != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read matches"})
			return
		}
		results = append(results, gin.H{"student_id": uid, "full_name": name, "university": university, "department": department, "year_of_study": year, "semester": semester, "cgpa": cgpa})
		matchesCount++
	}
	if rows.Err() != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read matches"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"matches": results})
}
