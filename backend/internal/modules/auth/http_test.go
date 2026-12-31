package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeHTTPAuthService struct {
	registerResult AuthResult
	registerError  error
	loginResult    AuthResult
	loginError     error
	refreshResult  AuthResult
	refreshError   error
	logoutError    error

	registerCalls int
	loginCalls    int
	refreshCalls  int
	logoutCalls   int
}

func (f *fakeHTTPAuthService) Register(_ context.Context, _ RegisterStudentParams) (AuthResult, error) {
	f.registerCalls++
	return f.registerResult, f.registerError
}

func (f *fakeHTTPAuthService) Login(_ context.Context, _, _ string) (AuthResult, error) {
	f.loginCalls++
	return f.loginResult, f.loginError
}

func (f *fakeHTTPAuthService) Refresh(_ context.Context, _ string) (AuthResult, error) {
	f.refreshCalls++
	return f.refreshResult, f.refreshError
}

func (f *fakeHTTPAuthService) Logout(_ context.Context, _ string) error {
	f.logoutCalls++
	return f.logoutError
}

func newHTTPTestRouter(service *fakeHTTPAuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHTTPHandler(service)

	router.POST("/register", handler.Register)
	router.POST("/login", handler.Login)
	router.POST("/refresh", handler.Refresh)
	router.POST("/logout", handler.Logout)
	router.GET("/me", handler.Me)

	return router
}

func performJSONRequest(router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func TestHTTPRegisterSuccess(t *testing.T) {
	service := &fakeHTTPAuthService{
		registerResult: AuthResult{
			UserID:       "student-123",
			Role:         "STUDENT",
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
		},
	}
	router := newHTTPTestRouter(service)

	body := `{
"full_name":"Test Student",
"email":"student@example.com",
"password":"StrongPassword123",
"university_id":"university-123",
"university_student_id":"STU-100",
"department_id":"department-123",
"year_of_study":3,
"semester":1,
"cgpa":3.5
}`

	recorder := performJSONRequest(router, http.MethodPost, "/register", body)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, recorder.Code, recorder.Body.String())
	}

	if service.registerCalls != 1 {
		t.Fatalf("expected one registration call, got %d", service.registerCalls)
	}

	for _, expected := range []string{
		`"user_id":"student-123"`,
		`"role":"STUDENT"`,
		`"access_token":"access-token"`,
		`"refresh_token":"refresh-token"`,
	} {
		if !strings.Contains(recorder.Body.String(), expected) {
			t.Errorf("response does not contain %s", expected)
		}
	}
}

func TestHTTPRegisterMapsInvalidRegistration(t *testing.T) {
	service := &fakeHTTPAuthService{
		registerError: ErrInvalidRegistration,
	}
	router := newHTTPTestRouter(service)

	body := `{"full_name":""}`
	recorder := performJSONRequest(router, http.MethodPost, "/register", body)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestHTTPLoginSuccess(t *testing.T) {
	service := &fakeHTTPAuthService{
		loginResult: AuthResult{
			UserID:       "student-123",
			Role:         "STUDENT",
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
		},
	}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(
		router,
		http.MethodPost,
		"/login",
		`{"university_student_id":"STU-100","password":"StrongPassword123"}`,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	if service.loginCalls != 1 {
		t.Fatalf("expected one login call, got %d", service.loginCalls)
	}
}

func TestHTTPLoginMapsInvalidCredentials(t *testing.T) {
	service := &fakeHTTPAuthService{
		loginError: ErrInvalidCredentials,
	}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(
		router,
		http.MethodPost,
		"/login",
		`{"university_student_id":"STU-100","password":"wrong-password"}`,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestHTTPRefreshSuccess(t *testing.T) {
	service := &fakeHTTPAuthService{
		refreshResult: AuthResult{
			UserID:       "student-123",
			Role:         "STUDENT",
			AccessToken:  "new-access-token",
			RefreshToken: "new-refresh-token",
		},
	}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(
		router,
		http.MethodPost,
		"/refresh",
		`{"refresh_token":"old-refresh-token"}`,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	if service.refreshCalls != 1 {
		t.Fatalf("expected one refresh call, got %d", service.refreshCalls)
	}
}

func TestHTTPRefreshMapsInvalidToken(t *testing.T) {
	service := &fakeHTTPAuthService{
		refreshError: ErrInvalidRefreshToken,
	}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(
		router,
		http.MethodPost,
		"/refresh",
		`{"refresh_token":"invalid-token"}`,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestHTTPLogoutSuccess(t *testing.T) {
	service := &fakeHTTPAuthService{}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(
		router,
		http.MethodPost,
		"/logout",
		`{"refresh_token":"refresh-token"}`,
	)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, recorder.Code)
	}

	if service.logoutCalls != 1 {
		t.Fatalf("expected one logout call, got %d", service.logoutCalls)
	}
}

func TestHTTPLogoutMapsInternalError(t *testing.T) {
	service := &fakeHTTPAuthService{
		logoutError: errors.New("database connection details must not be exposed"),
	}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(
		router,
		http.MethodPost,
		"/logout",
		`{"refresh_token":"refresh-token"}`,
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}

	if strings.Contains(recorder.Body.String(), "database connection details") {
		t.Fatal("internal error details were exposed in the response")
	}
}

func TestHTTPHandlersRejectMalformedJSON(t *testing.T) {
	service := &fakeHTTPAuthService{}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(
		router,
		http.MethodPost,
		"/login",
		`{"university_student_id":`,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}

	if service.loginCalls != 0 {
		t.Fatal("service must not be called for malformed JSON")
	}
}

func TestHTTPMeRequiresAuthenticatedIdentity(t *testing.T) {
	service := &fakeHTTPAuthService{}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(router, http.MethodGet, "/me", "")

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestHTTPMeReturnsAuthenticatedIdentity(t *testing.T) {
	service := &fakeHTTPAuthService{}
	router := newHTTPTestRouter(service)

	router.GET("/authenticated-me", func(c *gin.Context) {
		c.Set("authenticated_user_id", "student-123")
		c.Set("authenticated_user_role", "STUDENT")
	}, NewHTTPHandler(service).Me)

	recorder := performJSONRequest(router, http.MethodGet, "/authenticated-me", "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	if !strings.Contains(recorder.Body.String(), `"user_id":"student-123"`) {
		t.Fatalf("expected authenticated user ID in response, got %s", recorder.Body.String())
	}
}

func TestHTTPRegisterDoesNotExposeInternalErrors(t *testing.T) {
	service := &fakeHTTPAuthService{
		registerError: errors.New("sensitive database details"),
	}
	router := newHTTPTestRouter(service)

	recorder := performJSONRequest(
		router,
		http.MethodPost,
		"/register",
		`{"full_name":"Test Student"}`,
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}

	if strings.Contains(recorder.Body.String(), "sensitive database details") {
		t.Fatal("internal error details were exposed in the response")
	}
}
