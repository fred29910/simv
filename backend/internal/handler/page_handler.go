package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/svappc/simv/backend/internal/config"
	"github.com/svappc/simv/backend/internal/middleware"
)

type PageHandler struct {
	cfg *config.Config
}

func NewPageHandler(cfg *config.Config) *PageHandler {
	return &PageHandler{cfg: cfg}
}

// LoginPage renders the login page. If the user already has an access_token
// cookie, they are redirected to the dashboard instead.
func (h *PageHandler) LoginPage(c *gin.Context) {
	_, err := c.Cookie("access_token")
	if err == nil {
		c.Redirect(http.StatusFound, "/dashboard")
		return
	}
	// Templ component rendering will be added here.
	c.HTML(http.StatusOK, "", nil)
}

func (h *PageHandler) Dashboard(c *gin.Context) {
	_, username, roles, _ := middleware.GetCurrentUser(c)
	c.HTML(http.StatusOK, "", gin.H{
		"title":    "仪表盘",
		"username": username,
		"roles":    roles,
	})
}

func (h *PageHandler) AdminUsers(c *gin.Context) {
	_, username, roles, _ := middleware.GetCurrentUser(c)
	c.HTML(http.StatusOK, "", gin.H{
		"title":    "用户管理",
		"username": username,
		"roles":    roles,
	})
}
