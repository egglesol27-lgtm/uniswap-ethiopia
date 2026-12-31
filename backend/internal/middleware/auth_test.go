package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/uniswap-ethiopia/backend/internal/platform/security"
)

func newTestJWTService(t *testing.T) *security.JWTService {
	t.Helper()

	service, err := security.NewJWTService(
		"middleware-test-secret-that-is-at-least-32-bytes",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("create JWT service: %v", err)
	}

	return service
}

func performRequest(router http.Handler, authorization string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestAuthenticateAllowsValidAccessToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwtService := newTestJWTService(t)
	userID := uuid.NewString()

	token, err := jwtService.GenerateAccessToken(userID, "STUDENT")
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	router := gin.New()
	router.GET(
		"/protected",
		Authenticate(jwtService),
		func(c *gin.Context) {
			id, idOK := AuthenticatedUserID(c)
			role, roleOK := AuthenticatedUserRole(c)

			if !idOK || !roleOK {
				c.Status(http.StatusInternalServerError)
				return
			}

			if id != userID || role != "STUDENT" {
				c.Status(http.StatusInternalServerError)
				return
			}

			c.Status(http.StatusOK)
		},
	)

	recorder := performRequest(router, "Bearer "+token)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestAuthenticateRejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/protected", Authenticate(newTestJWTService(t)))

	recorder := performRequest(router, "")

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestAuthenticateRejectsMalformedAuthorizationHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/protected", Authenticate(newTestJWTService(t)))

	recorder := performRequest(router, "Basic invalid-token")

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestAuthenticateRejectsInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/protected", Authenticate(newTestJWTService(t)))

	recorder := performRequest(router, "Bearer invalid.jwt.token")

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestAuthenticateRejectsExpiredToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwtService, err := security.NewJWTService(
		"middleware-test-secret-that-is-at-least-32-bytes",
		time.Nanosecond,
	)
	if err != nil {
		t.Fatalf("create JWT service: %v", err)
	}

	token, err := jwtService.GenerateAccessToken(uuid.NewString(), "STUDENT")
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	time.Sleep(2 * time.Millisecond)

	router := gin.New()
	router.GET("/protected", Authenticate(jwtService))

	recorder := performRequest(router, "Bearer "+token)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestRequireRolesAllowsAuthorizedRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET(
		"/protected",
		func(c *gin.Context) {
			c.Set(string(userRoleContextKey), "SYSTEM_ADMIN")
			c.Next()
		},
		RequireRoles("SYSTEM_ADMIN"),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	recorder := performRequest(router, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestRequireRolesRejectsUnauthorizedRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET(
		"/protected",
		func(c *gin.Context) {
			c.Set(string(userRoleContextKey), "STUDENT")
			c.Next()
		},
		RequireRoles("SYSTEM_ADMIN"),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	recorder := performRequest(router, "")

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, recorder.Code)
	}
}

func TestRequireRolesRejectsMissingIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET(
		"/protected",
		RequireRoles("SYSTEM_ADMIN"),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	recorder := performRequest(router, "")

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestAuthenticateRejectsNilJWTService(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/protected", Authenticate(nil))

	recorder := performRequest(router, "Bearer any-token")

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}
}
func TestAuthenticateBlocksOfficerUntilTemporaryPasswordChanged(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwtService := newTestJWTService(t)

	token, err := jwtService.GenerateAccessTokenWithPasswordChange(
		uuid.NewString(),
		"UNIVERSITY_OFFICER",
		true,
	)
	if err != nil {
		t.Fatalf("generate temporary-password token: %v", err)
	}

	router := gin.New()
	router.Any("/protected", Authenticate(jwtService))
	router.Any(passwordChangePath, Authenticate(jwtService))

	testCases := []struct {
		name   string
		method string
		path   string
	}{
		{
			name:   "normal protected route",
			method: http.MethodGet,
			path:   "/protected",
		},
		{
			name:   "password endpoint with wrong method",
			method: http.MethodGet,
			path:   passwordChangePath,
		},
		{
			name:   "normal route with POST",
			method: http.MethodPost,
			path:   "/protected",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, nil)
			request.Header.Set("Authorization", "Bearer "+token)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusForbidden {
				t.Fatalf(
					"expected status %d, got %d",
					http.StatusForbidden,
					recorder.Code,
				)
			}
		})
	}
}

func TestAuthenticateAllowsTemporaryPasswordChangeEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwtService := newTestJWTService(t)
	userID := uuid.NewString()

	token, err := jwtService.GenerateAccessTokenWithPasswordChange(
		userID,
		"UNIVERSITY_OFFICER",
		true,
	)
	if err != nil {
		t.Fatalf("generate temporary-password token: %v", err)
	}

	router := gin.New()
	router.POST(
		passwordChangePath,
		Authenticate(jwtService),
		func(c *gin.Context) {
			id, idOK := AuthenticatedUserID(c)
			role, roleOK := AuthenticatedUserRole(c)

			if !idOK || !roleOK {
				c.Status(http.StatusInternalServerError)
				return
			}

			if id != userID || role != "UNIVERSITY_OFFICER" {
				c.Status(http.StatusInternalServerError)
				return
			}

			if !MustChangePassword(c) {
				c.Status(http.StatusInternalServerError)
				return
			}

			c.Status(http.StatusNoContent)
		},
	)

	request := httptest.NewRequest(http.MethodPost, passwordChangePath, nil)
	request.Header.Set("Authorization", "Bearer "+token)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNoContent,
			recorder.Code,
		)
	}
}