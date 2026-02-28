package handler

import (
	"game-lobby-server/internal/middleware"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/service"

	"github.com/gin-gonic/gin"
)

type CheckinHandler struct {
	Svc *service.CheckinService
}

func (h *CheckinHandler) GetStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	status, err := h.Svc.GetStatus(userID)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, status)
}

func (h *CheckinHandler) DoCheckin(c *gin.Context) {
	userID := middleware.GetUserID(c)
	result, err := h.Svc.DoCheckin(userID)
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.SuccessWithMsg(c, result, "签到成功")
}
