package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func (h *Handler) Logout(c *gin.Context) {
	ctx := c.Request.Context()

	if refreshToken, err := c.Cookie(RefreshCookieName); err == nil && refreshToken != "" {
		if sessionId, _, ok := strings.Cut(refreshToken, "."); ok && sessionId != "" {
			if err := h.authService.Logout(ctx, sessionId); err != nil {
				h.logger.Error(ctx, err)
			}
		}
	}

	h.clearAuthCookies(c)
	c.Status(http.StatusNoContent)
}
