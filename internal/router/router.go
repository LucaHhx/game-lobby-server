package router

import (
	"game-lobby-server/internal/handler"
	"game-lobby-server/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Handlers struct {
	Auth         *handler.AuthHandler
	Home         *handler.HomeHandler
	Game         *handler.GameHandler
	Checkin      *handler.CheckinHandler
	User         *handler.UserHandler
	Notification *handler.NotificationHandler
}

func Setup(r *gin.Engine, db *gorm.DB, logger *zap.Logger, h *Handlers) {
	r.Use(middleware.CORS())
	r.Use(middleware.Logger(logger))
	r.Use(gin.Recovery())

	api := r.Group("/api/v1")
	{
		// Auth - 公开
		auth := api.Group("/auth")
		{
			auth.POST("/send-otp", h.Auth.SendOTP)
			auth.POST("/login", h.Auth.Login)
			auth.POST("/google", h.Auth.GoogleLogin)
			auth.POST("/refresh", h.Auth.Refresh)
		}
		// Auth - 需登录
		authProtected := api.Group("/auth")
		authProtected.Use(middleware.JWTAuth(db))
		{
			authProtected.POST("/logout", h.Auth.Logout)
		}

		// Home - 公开
		home := api.Group("/home")
		{
			home.GET("/banners", h.Home.GetBanners)
			home.GET("/trending", h.Home.GetTrending)
			home.GET("/recent-wins", h.Home.GetRecentWins)
			home.GET("/latest-bets", h.Home.GetLatestBets)
			home.GET("/providers", h.Home.GetProviders)
			home.GET("/selections", h.Home.GetSelections)
		}

		// Games - 混合
		games := api.Group("/games")
		games.Use(middleware.OptionalAuth(db))
		{
			games.GET("", h.Game.ListGames)
			games.GET("/search", h.Game.SearchGames)
			games.GET("/hot-tags", h.Game.GetHotTags)
		}
		gamesProtected := api.Group("/games")
		gamesProtected.Use(middleware.JWTAuth(db))
		{
			gamesProtected.GET("/:id", h.Game.GetGame)
			gamesProtected.POST("/:id/launch", h.Game.LaunchGame)
		}

		// Checkin - 需登录
		checkin := api.Group("/checkin")
		checkin.Use(middleware.JWTAuth(db))
		{
			checkin.GET("/status", h.Checkin.GetStatus)
			checkin.POST("", h.Checkin.DoCheckin)
		}

		// User - 需登录
		user := api.Group("/user")
		user.Use(middleware.JWTAuth(db))
		{
			user.GET("/profile", h.User.GetProfile)
			user.PUT("/profile", h.User.UpdateProfile)
			user.GET("/game-records", h.User.GetGameRecords)
			user.GET("/coin-logs", h.User.GetCoinLogs)
			user.GET("/favorites", h.User.GetFavorites)
			user.POST("/favorites/:gameId", h.User.ToggleFavorite)
		}

		// Notification - 需登录
		notif := api.Group("/notifications")
		notif.Use(middleware.JWTAuth(db))
		{
			notif.GET("", h.Notification.GetNotifications)
			notif.POST("/:id/read", h.Notification.MarkRead)
		}
	}
}
