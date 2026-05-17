package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shin-lang/auth-service/internal/config"
	"github.com/shin-lang/auth-service/internal/middleware"
	"github.com/shin-lang/auth-service/internal/service"
	"github.com/shin-lang/auth-service/pkg/jwt"
)

type AuthHandler struct {
	svc *service.AuthService
	cfg *config.Config
}

func NewAuth(svc *service.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{svc: svc, cfg: cfg}
}

type registerRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	DisplayName string `json:"display_name"`
	UILang      string `json:"ui_lang"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type authResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
	User    any    `json:"user"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_payload"), "detail": err.Error()})
		return
	}
	u, token, err := h.svc.Register(req.Email, req.Password, req.DisplayName, req.UILang)
	if err != nil {
		if errors.Is(err, service.ErrEmailExists) {
			c.JSON(http.StatusConflict, gin.H{"error": middleware.T(c, "error.email_exists")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	c.JSON(http.StatusCreated, authResponse{
		Message: middleware.T(c, "auth.register_success"),
		Token:   token,
		User:    u,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_payload"), "detail": err.Error()})
		return
	}
	u, token, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCreds) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": middleware.T(c, "error.invalid_credentials")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	c.JSON(http.StatusOK, authResponse{
		Message: middleware.T(c, "auth.login_success"),
		Token:   token,
		User:    u,
	})
}

// Me GET /api/v1/auth/me
// Trả về thông tin user dựa trên JWT trong Authorization header.
func (h *AuthHandler) Me(c *gin.Context) {
	raw := c.GetHeader("Authorization")
	token := strings.TrimPrefix(raw, "Bearer ")
	if token == "" || token == raw {
		c.JSON(http.StatusUnauthorized, gin.H{"error": middleware.T(c, "error.missing_token")})
		return
	}
	claims, err := jwt.Parse(h.cfg.JWTSecret, token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": middleware.T(c, "error.invalid_token")})
		return
	}
	u, err := h.svc.FindByID(claims.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": middleware.T(c, "error.not_found")})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": u})
}
