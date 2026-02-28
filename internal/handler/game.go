package handler

import (
	"strconv"

	"game-lobby-server/internal/middleware"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/service"

	"github.com/gin-gonic/gin"
)

type GameHandler struct {
	Svc *service.GameService
}

func (h *GameHandler) ListGames(c *gin.Context) {
	category := c.Query("category")
	providerCode := c.Query("provider_code")
	page := getQueryInt(c, "page", 1)
	pageSize := getQueryInt(c, "page_size", 20)
	if pageSize > 50 {
		pageSize = 50
	}

	userID := middleware.GetUserID(c)

	items, total, err := h.Svc.ListGames(category, providerCode, page, pageSize, userID)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	pkg.SuccessPage(c, items, total, page, pageSize)
}

func (h *GameHandler) SearchGames(c *gin.Context) {
	q := c.Query("q")
	if len(q) < 2 {
		pkg.Fail(c, 1000, "搜索关键词至少2个字符")
		return
	}
	page := getQueryInt(c, "page", 1)
	pageSize := getQueryInt(c, "page_size", 20)

	items, total, err := h.Svc.SearchGames(q, page, pageSize)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	pkg.SuccessPage(c, items, total, page, pageSize)
}

func (h *GameHandler) GetHotTags(c *gin.Context) {
	tags, err := h.Svc.GetHotTags()
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, tags)
}

func (h *GameHandler) LaunchGame(c *gin.Context) {
	gameID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrParam)
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.Svc.LaunchGame(userID, uint(gameID))
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	pkg.Success(c, result)
}

func (h *GameHandler) GetGame(c *gin.Context) {
	gameID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrParam)
		return
	}

	userID := middleware.GetUserID(c)
	detail, err := h.Svc.GetGame(uint(gameID), userID)
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	pkg.Success(c, detail)
}
