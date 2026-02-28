package handler

import (
	"strconv"

	"game-lobby-server/internal/middleware"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	Svc *service.UserService
}

type updateProfileReq struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.Svc.GetProfile(userID)
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, user)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	var req updateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailWithErr(c, pkg.ErrParam)
		return
	}

	userID := middleware.GetUserID(c)
	user, err := h.Svc.UpdateProfile(userID, req.Nickname, req.Avatar)
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, user)
}

func (h *UserHandler) GetGameRecords(c *gin.Context) {
	userID := middleware.GetUserID(c)
	page := getQueryInt(c, "page", 1)
	pageSize := getQueryInt(c, "page_size", 20)

	items, total, err := h.Svc.GetGameRecords(userID, page, pageSize)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.SuccessPage(c, items, total, page, pageSize)
}

func (h *UserHandler) GetCoinLogs(c *gin.Context) {
	userID := middleware.GetUserID(c)
	logType := 0
	if t := c.Query("type"); t != "" {
		logType, _ = strconv.Atoi(t)
	}
	page := getQueryInt(c, "page", 1)
	pageSize := getQueryInt(c, "page_size", 20)

	items, total, err := h.Svc.GetCoinLogs(userID, logType, page, pageSize)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.SuccessPage(c, items, total, page, pageSize)
}

func (h *UserHandler) GetFavorites(c *gin.Context) {
	userID := middleware.GetUserID(c)
	page := getQueryInt(c, "page", 1)
	pageSize := getQueryInt(c, "page_size", 20)

	items, total, err := h.Svc.GetFavorites(userID, page, pageSize)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.SuccessPage(c, items, total, page, pageSize)
}

func (h *UserHandler) ToggleFavorite(c *gin.Context) {
	gameID, err := strconv.ParseUint(c.Param("gameId"), 10, 64)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrParam)
		return
	}

	userID := middleware.GetUserID(c)
	isFav, err := h.Svc.ToggleFavorite(userID, uint(gameID))
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	msg := "取消收藏"
	if isFav {
		msg = "收藏成功"
	}
	pkg.SuccessWithMsg(c, gin.H{"is_favorited": isFav}, msg)
}
