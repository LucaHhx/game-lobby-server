package handler

import (
	"strconv"

	"game-lobby-server/internal/middleware"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/service"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	Svc *service.NotificationService
}

func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	userID := middleware.GetUserID(c)
	page := getQueryInt(c, "page", 1)
	pageSize := getQueryInt(c, "page_size", 20)

	result, err := h.Svc.GetNotifications(userID, page, pageSize)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, result)
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if err := h.Svc.MarkRead(userID, uint(id)); err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, nil)
}
