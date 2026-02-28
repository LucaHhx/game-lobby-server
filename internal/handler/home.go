package handler

import (
	"strconv"

	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/service"

	"github.com/gin-gonic/gin"
)

type HomeHandler struct {
	Svc *service.HomeService
}

func (h *HomeHandler) GetBanners(c *gin.Context) {
	banners, err := h.Svc.GetBanners()
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, banners)
}

func (h *HomeHandler) GetTrending(c *gin.Context) {
	limit := getQueryInt(c, "limit", 10)
	games, err := h.Svc.GetTrendingGames(limit)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, games)
}

func (h *HomeHandler) GetRecentWins(c *gin.Context) {
	limit := getQueryInt(c, "limit", 10)
	wins, err := h.Svc.GetRecentWins(limit)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, wins)
}

func (h *HomeHandler) GetLatestBets(c *gin.Context) {
	limit := getQueryInt(c, "limit", 20)
	bets, err := h.Svc.GetLatestBets(limit)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, bets)
}

func (h *HomeHandler) GetProviders(c *gin.Context) {
	providers, err := h.Svc.GetProviders()
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, providers)
}

func (h *HomeHandler) GetSelections(c *gin.Context) {
	games, err := h.Svc.GetSelections()
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}
	pkg.Success(c, games)
}

func getQueryInt(c *gin.Context, key string, defaultVal int) int {
	val := c.Query(key)
	if val == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(val)
	if err != nil || n <= 0 {
		return defaultVal
	}
	return n
}
