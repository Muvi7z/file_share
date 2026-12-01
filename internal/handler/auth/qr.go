package auth

import (
	"file_share/internal/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) Start(c *gin.Context) {
	ctx := c.Request.Context()

	var device entity.Device

	err := c.ShouldBindJSON(&device)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.QRService.CreateQR(ctx, device)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *Handler) Poll(c *gin.Context) {
	//проверка статуса по deviceCode

	ctx := c.Request.Context()
	var qr entity.QR

	err := c.ShouldBindJSON(&qr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.QRService.PollQR(ctx, qr.DeviceCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := entity.QRPollResponse{
		Status: res.Status,
	}

	if res.Status == entity.QRStatusApproved {
		auth := res.LoginResponse
		h.setAuthCookies(c, auth.Token.AccessToken, auth.Token.RefreshToken, h.accessTokenTTL, h.refreshTokenTTL)
		response.User = &auth.User
	}

	c.JSON(http.StatusOK, response)
	return
}

func (h *Handler) Approve(c *gin.Context) {
	ctx := c.Request.Context()
	var qr entity.QR

	user, ok := ctx.Value("user").(entity.MeUser)
	if !ok || user.UserId == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	err := c.ShouldBindJSON(&qr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.QRService.Approve(ctx, qr.Code, user.UserId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": entity.QRStatusApproved})

}
