package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/svappc/simv/backend/internal/config"
	"github.com/svappc/simv/backend/internal/middleware"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
}

type LoginRequest struct {
	Username string `json:"username" form:"username" binding:"required"`
	Password string `json:"password" form:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBind(&req); err != nil {
		if c.GetHeader("HX-Request") == "true" {
			c.Header("HX-Retarget", "#error-message")
			c.Header("HX-Reswap", "innerHTML")
			c.String(http.StatusBadRequest, `<div class="error-message">请输入用户名和密码</div>`)
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": "请输入用户名和密码",
		})
		return
	}

	// In production: lookup user from DB and verify password hash.
	//   user, err := FindUserByUsername(h.db, req.Username)
	//   if err != nil || !bcrypt.CompareHashAndPassword(user.PasswordHash, req.Password) {
	//       c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials"})
	//       return
	//   }

	tokens, err := middleware.GenerateTokenPair(1, req.Username, []string{"user"}, h.cfg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token_failed"})
		return
	}

	middleware.SetTokenCookies(c, tokens, h.cfg)

	if c.GetHeader("HX-Request") == "true" {
		c.Header("HX-Redirect", "/dashboard")
		c.Status(http.StatusOK)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "登录成功",
		"expires_in": tokens.ExpiresIn,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	middleware.ClearTokenCookies(c)

	if c.GetHeader("HX-Request") == "true" {
		c.Header("HX-Redirect", "/login")
		c.Status(http.StatusOK)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已退出登录"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, username, roles, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// In production: fetch actual permission codes from Casbin.
	c.JSON(http.StatusOK, gin.H{
		"user_id":     userID,
		"username":    username,
		"roles":       roles,
		"permissions": []string{"user:view", "user:edit", "order:view"},
	})
}

func (h *AuthHandler) GetUserPermissions(c *gin.Context) {
	_, _, _, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// In production: query Casbin for all permissions based on roles.
	permissions := map[string]bool{
		"user:create": true,
		"user:edit":   true,
		"user:delete": false,
		"order:view":  true,
		"order:edit":  false,
		"admin:panel": false,
	}

	c.JSON(http.StatusOK, gin.H{
		"permissions": permissions,
	})
}
