package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/uniswap-ethiopia/backend/internal/platform/security"
)

type contextKey string

const (
	userIDContextKey      contextKey = "authenticated_user_id"
	userRoleContextKey    contextKey = "authenticated_user_role"
	mustChangePasswordKey contextKey = "must_change_password"
	passwordChangePath               = "/api/v1/auth/change-temporary-password"
)

func Authenticate(jwtService *security.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if jwtService == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "authentication service unavailable",
			})
			return
		}

		header := strings.TrimSpace(c.GetHeader("Authorization"))
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			unauthorized(c)
			return
		}

		claims, err := jwtService.ValidateAccessToken(parts[1])
		if err != nil {
			unauthorized(c)
			return
		}

		if claims.MustChangePassword &&
			(c.Request.Method != http.MethodPost || c.Request.URL.Path != passwordChangePath) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "password change required before accessing this resource",
				"code":  "PASSWORD_CHANGE_REQUIRED",
			})
			return
		}

		c.Set(string(userIDContextKey), claims.Subject)
		c.Set(string(userRoleContextKey), claims.Role)
		c.Set(string(mustChangePasswordKey), claims.MustChangePassword)
		c.Next()
	}
}

func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleValue, exists := c.Get(string(userRoleContextKey))
		if !exists {
			unauthorized(c)
			return
		}

		role, ok := roleValue.(string)
		if !ok || role == "" {
			unauthorized(c)
			return
		}

		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "insufficient permissions",
		})
	}
}

func AuthenticatedUserID(c *gin.Context) (string, bool) {
	value, exists := c.Get(string(userIDContextKey))
	if !exists {
		return "", false
	}
	userID, ok := value.(string)
	return userID, ok && userID != ""
}

func AuthenticatedUserRole(c *gin.Context) (string, bool) {
	value, exists := c.Get(string(userRoleContextKey))
	if !exists {
		return "", false
	}
	role, ok := value.(string)
	return role, ok && role != ""
}

func MustChangePassword(c *gin.Context) bool {
	value, exists := c.Get(string(mustChangePasswordKey))
	if !exists {
		return false
	}
	required, ok := value.(bool)
	return ok && required
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"error": "authentication required",
	})
}
