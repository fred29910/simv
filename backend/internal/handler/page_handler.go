package handler

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
	"github.com/svappc/simv/backend/internal/config"
	"github.com/svappc/simv/backend/internal/middleware"
	"github.com/svappc/simv/backend/templates/pages"
)

type PageHandler struct {
	cfg *config.Config
}

func NewPageHandler(cfg *config.Config) *PageHandler {
	return &PageHandler{cfg: cfg}
}

func renderTempl(c *gin.Context, status int, component templ.Component) {
	c.Status(status)
	c.Header("Content-Type", "text/html; charset=utf-8")
	component.Render(c.Request.Context(), c.Writer)
}

func (h *PageHandler) LoginPage(c *gin.Context) {
	_, err := c.Cookie("access_token")
	if err == nil {
		c.Redirect(http.StatusFound, "/dashboard")
		return
	}
	renderTempl(c, http.StatusOK, pages.LoginPage())
}

func (h *PageHandler) Dashboard(c *gin.Context) {
	_, username, roles, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	renderTempl(c, http.StatusOK, pages.Dashboard(username, roles, nil))
}

func (h *PageHandler) AdminUsers(c *gin.Context) {
	_, username, roles, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	renderTempl(c, http.StatusOK, pages.Dashboard("用户管理 - "+username, roles, nil))
}
