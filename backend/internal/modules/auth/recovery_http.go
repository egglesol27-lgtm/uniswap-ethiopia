package auth

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/uniswap-ethiopia/backend/internal/middleware"
)

type RecoveryHTTPHandler struct {
	service *RecoveryService
}

func NewRecoveryHTTPHandler(service *RecoveryService) *RecoveryHTTPHandler {
	return &RecoveryHTTPHandler{service: service}
}

func (h *RecoveryHTTPHandler) RequestPasswordReset(c *gin.Context) {
	var request struct {
		Identifier string `json:"identifier"`
		Email      string `json:"email"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	identifier := strings.TrimSpace(request.Identifier)
	email := strings.TrimSpace(request.Email)
	if identifier == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "identifier is required"})
		return
	}

	var err error
	if strings.Contains(identifier, "@") {
		err = h.service.RequestOfficerReset(c.Request.Context(), identifier)
	} else {
		if email == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "registered email is required"})
			return
		}
		err = h.service.RequestStudentReset(c.Request.Context(), identifier, email)
	}

	if err != nil {
		log.Printf("password recovery request failed: %v", err)
		if errors.Is(err, ErrRecoveryEmailUnavailable) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "password recovery email service is not configured"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to process recovery request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "If the account details are eligible, password recovery instructions will be sent to the registered email address.",
	})
}

func (h *RecoveryHTTPHandler) CompletePasswordReset(c *gin.Context) {
	var request struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if strings.TrimSpace(request.Token) == "" || len(request.NewPassword) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a valid token and password of at least 8 characters are required"})
		return
	}

	if err := h.service.CompleteReset(c.Request.Context(), request.Token, request.NewPassword); err != nil {
		if errors.Is(err, ErrInvalidPasswordResetToken) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "reset link is invalid or expired"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to reset password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password reset successfully"})
}

func (h *RecoveryHTTPHandler) ListOfficerRequests(c *gin.Context) {
	requests, err := h.service.ListPendingOfficerRequests(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load officer recovery requests"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"requests": requests})
}

func (h *RecoveryHTTPHandler) SendOfficerResetLink(c *gin.Context) {
	adminID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	requestID := strings.TrimSpace(c.Param("id"))
	if requestID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid recovery request ID"})
		return
	}

	if err := h.service.AuthorizeOfficerReset(c.Request.Context(), requestID, adminID); err != nil {
		log.Printf("password recovery request failed: %v", err)
		if errors.Is(err, ErrRecoveryEmailUnavailable) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "password recovery email service is not configured"})
			return
		}
		if errors.Is(err, ErrOfficerRecoveryRequestInvalid) {
			c.JSON(http.StatusConflict, gin.H{"error": "recovery request is no longer pending"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to send password reset link"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password reset link sent to the officer's registered email"})
}

const resetPasswordHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>Reset password - UniSwap</title>
<style>
*{box-sizing:border-box}body{margin:0;min-height:100vh;display:grid;place-items:center;background:#0b1220;color:#fff;font-family:Arial,sans-serif;padding:20px}.panel{width:100%;max-width:420px;background:#172438;padding:30px;border-radius:16px}h1{margin-top:0;color:#14b8a6}p{color:#b8c5d6;line-height:1.5}label{display:block;margin:18px 0 7px}input{width:100%;padding:13px;border:1px solid #40516a;border-radius:8px;background:#0b1220;color:white;font-size:16px}button{width:100%;margin-top:22px;padding:14px;border:0;border-radius:8px;background:#14b8a6;color:#0b1220;font-weight:bold;font-size:16px;cursor:pointer}button:disabled{opacity:.6}#message{margin-top:16px;overflow-wrap:anywhere}
</style>
</head>
<body>
<main class="panel">
<h1>Reset your password</h1>
<p>Choose a new password for your UniSwap account. Your password must contain at least 8 characters.</p>
<form id="resetForm">
<label for="password">New password</label>
<input id="password" type="password" minlength="8" autocomplete="new-password" required>
<label for="confirm">Confirm new password</label>
<input id="confirm" type="password" minlength="8" autocomplete="new-password" required>
<button id="submit" type="submit">Set new password</button>
</form>
<p id="message" role="status" aria-live="polite"></p>
</main>
<script>
const token = new URLSearchParams(window.location.search).get("token") || "";
const form = document.getElementById("resetForm");
const message = document.getElementById("message");
const submit = document.getElementById("submit");
if (!token) {
    message.textContent = "This reset link is missing its token. Request a new password reset link.";
    submit.disabled = true;
}
form.addEventListener("submit", async function(event) {
    event.preventDefault();
    const password = document.getElementById("password").value;
    const confirm = document.getElementById("confirm").value;
    if (password.length < 8) {
        message.textContent = "Password must be at least 8 characters.";
        return;
    }
    if (password !== confirm) {
        message.textContent = "The passwords do not match.";
        return;
    }
    submit.disabled = true;
    message.textContent = "Updating your password...";
    try {
        const response = await fetch("/api/v1/auth/password-reset/complete", {
            method: "POST",
            headers: {"Content-Type": "application/json"},
            body: JSON.stringify({token: token, new_password: password})
        });
        const result = await response.json().catch(function() { return {}; });
        if (!response.ok) {
            throw new Error(result.error || "The reset link is invalid or expired. Request a new one.");
        }
        form.reset();
        message.textContent = "Your password has been reset successfully. You can now return to the UniSwap app and sign in.";
        form.hidden = true;
    } catch (error) {
        message.textContent = error.message || "Unable to reset password. Please try again.";
        submit.disabled = false;
    }
});
</script>
</body>
</html>`

func (h *RecoveryHTTPHandler) ResetPasswordPage(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "no-referrer")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(resetPasswordHTML))
}
