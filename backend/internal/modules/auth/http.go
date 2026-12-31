package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/uniswap-ethiopia/backend/internal/middleware"
)

const maxAuthRequestBody = 1 << 20

type httpAuthService interface {
	Register(context.Context, RegisterStudentParams) (AuthResult, error)
	Login(context.Context, string, string) (AuthResult, error)
	Refresh(context.Context, string) (AuthResult, error)
	Logout(context.Context, string) error
}

type HTTPHandler struct {
	service httpAuthService
}

type registerRequest struct {
	FullName            string  `json:"full_name"`
	Email               string  `json:"email"`
	Password            string  `json:"password"`
	UniversityID        string  `json:"university_id"`
	UniversityStudentID string  `json:"university_student_id"`
	DepartmentID        string  `json:"department_id"`
	YearOfStudy         int     `json:"year_of_study"`
	Semester            int     `json:"semester"`
	CGPA                float64 `json:"cgpa"`
}

type loginRequest struct {
	Identifier          string `json:"identifier"`
	Email               string `json:"email"`
	UniversityStudentID string `json:"university_student_id"`
	Password            string `json:"password"`
}
type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type changeTemporaryPasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type authResponse struct {
	UserID             string `json:"user_id"`
	Role               string `json:"role"`
	AccessToken        string `json:"access_token"`
	RefreshToken       string `json:"refresh_token"`
	MustChangePassword bool   `json:"must_change_password"`
}

func NewHTTPHandler(service httpAuthService) *HTTPHandler {
	return &HTTPHandler{service: service}
}

func (h *HTTPHandler) Register(c *gin.Context) {
	var request registerRequest
	if !bindAuthJSON(c, &request) {
		return
	}

	result, err := h.service.Register(c.Request.Context(), RegisterStudentParams{
		FullName:            request.FullName,
		Email:               request.Email,
		Password:            request.Password,
		UniversityID:        request.UniversityID,
		UniversityStudentID: request.UniversityStudentID,
		DepartmentID:        request.DepartmentID,
		YearOfStudy:         request.YearOfStudy,
		Semester:            request.Semester,
		CGPA:                request.CGPA,
	})
	if err != nil {
		writeAuthError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toAuthResponse(result))
}

func (h *HTTPHandler) Login(c *gin.Context) {
	var request loginRequest
	if !bindAuthJSON(c, &request) {
		return
	}

	identifier := request.Identifier
	if identifier == "" {
		identifier = request.Email
	}
	if identifier == "" {
		identifier = request.UniversityStudentID
	}

	result, err := h.service.Login(c.Request.Context(), identifier, request.Password)
	if err != nil {
		writeAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, toAuthResponse(result))
}
func (h *HTTPHandler) Refresh(c *gin.Context) {
	var request refreshRequest
	if !bindAuthJSON(c, &request) {
		return
	}

	result, err := h.service.Refresh(c.Request.Context(), request.RefreshToken)
	if err != nil {
		writeAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, toAuthResponse(result))
}

func (h *HTTPHandler) ChangeTemporaryPassword(c *gin.Context) {
	userID, userOK := middleware.AuthenticatedUserID(c)
	role, roleOK := middleware.AuthenticatedUserRole(c)
	if !userOK || !roleOK || role != "UNIVERSITY_OFFICER" || !middleware.MustChangePassword(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "temporary password change is not available"})
		return
	}

	passwordService, ok := h.service.(interface {
		ChangeTemporaryPassword(context.Context, string, string, string) (AuthResult, error)
	})
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "password change service unavailable"})
		return
	}

	var request changeTemporaryPasswordRequest
	if !bindAuthJSON(c, &request) {
		return
	}

	result, err := passwordService.ChangeTemporaryPassword(
		c.Request.Context(), userID, request.CurrentPassword, request.NewPassword,
	)
	if err != nil {
		writeAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, toAuthResponse(result))
}

func (h *HTTPHandler) Logout(c *gin.Context) {
	var request refreshRequest
	if !bindAuthJSON(c, &request) {
		return
	}

	if err := h.service.Logout(c.Request.Context(), request.RefreshToken); err != nil {
		slog.Error("authentication logout failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to log out",
		})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *HTTPHandler) Me(c *gin.Context) {
	userID, exists := c.Get("authenticated_user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	role, exists := c.Get("authenticated_user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	id, idOK := userID.(string)
	userRole, roleOK := role.(string)
	if !idOK || !roleOK || id == "" || userRole == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": id,
		"role":    userRole,
	})
}

func bindAuthJSON(c *gin.Context, destination any) bool {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxAuthRequestBody,
	)

	if err := c.ShouldBindJSON(destination); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return false
	}

	return true
}

func toAuthResponse(result AuthResult) authResponse {
	return authResponse{
		UserID:             result.UserID,
		Role:               result.Role,
		AccessToken:        result.AccessToken,
		RefreshToken:       result.RefreshToken,
		MustChangePassword: result.MustChangePassword,
	}
}

func writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidRegistration):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid student registration details"})

	case errors.Is(err, ErrInvalidCredentials):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid University ID or password"})

	case errors.Is(err, ErrInvalidCurrentPassword):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})

	case errors.Is(err, ErrInvalidNewPassword):
		c.JSON(http.StatusBadRequest, gin.H{"error": "new password must be 8-128 characters and differ from the current password"})

	case errors.Is(err, ErrPasswordChangeNotRequired):
		c.JSON(http.StatusForbidden, gin.H{"error": "temporary password change is not available"})

	case errors.Is(err, ErrInvalidRefreshToken):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})

	case errors.Is(err, ErrEmailTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "email address is already registered"})

	case errors.Is(err, ErrUniversityIDTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "University ID is already registered"})

	case errors.Is(err, ErrUniversityUnavailable):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "selected university is unavailable"})

	case errors.Is(err, ErrDepartmentUnavailable):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "selected department is unavailable"})

	default:
		slog.Error("authentication request failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "an internal server error occurred",
		})
	}
}
