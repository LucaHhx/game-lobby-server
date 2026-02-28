package main

import (
	"flag"
	"fmt"
	"log"

	"game-lobby-server/config"
	"game-lobby-server/database"
	"game-lobby-server/internal/handler"
	"game-lobby-server/internal/mock"
	"game-lobby-server/internal/repository"
	"game-lobby-server/internal/router"
	"game-lobby-server/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	configPath := flag.String("config", "config/config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	if err := config.Load(*configPath); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化日志
	var logger *zap.Logger
	var err error
	if config.C.Server.Mode == "debug" {
		logger, err = zap.NewDevelopment()
	} else {
		logger, err = zap.NewProduction()
	}
	if err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	defer logger.Sync()

	// 初始化数据库
	db, err := database.Init()
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	logger.Info("数据库初始化成功")

	// Seed 初始数据
	database.Seed(db)
	logger.Info("初始数据填充完成")

	// 初始化 Repository
	userRepo := &repository.UserRepo{DB: db}
	otpRepo := &repository.OTPRepo{DB: db}
	blacklistRepo := &repository.TokenBlacklistRepo{DB: db}
	gameRepo := &repository.GameRepo{DB: db}
	providerRepo := &repository.ProviderRepo{DB: db}
	bannerRepo := &repository.BannerRepo{DB: db}
	checkinRepo := &repository.CheckinRepo{DB: db}
	coinLogRepo := &repository.CoinLogRepo{DB: db}
	favoriteRepo := &repository.FavoriteRepo{DB: db}
	gameRecordRepo := &repository.GameRecordRepo{DB: db}
	notifRepo := &repository.NotificationRepo{DB: db}
	hotTagRepo := &repository.HotSearchTagRepo{DB: db}

	// 初始化 Mock 服务
	otpSender := &mock.MockOTPSender{Logger: logger}
	gameAdapter := &mock.MockGameAdapter{Logger: logger}

	// 初始化 Service
	authSvc := &service.AuthService{
		DB:            db,
		UserRepo:      userRepo,
		OTPRepo:       otpRepo,
		BlacklistRepo: blacklistRepo,
		CoinLogRepo:   coinLogRepo,
		NotifRepo:     notifRepo,
		OTPSender:     otpSender,
	}
	homeSvc := &service.HomeService{
		BannerRepo:     bannerRepo,
		GameRepo:       gameRepo,
		ProviderRepo:   providerRepo,
		GameRecordRepo: gameRecordRepo,
	}
	gameSvc := &service.GameService{
		GameRepo:       gameRepo,
		FavoriteRepo:   favoriteRepo,
		GameRecordRepo: gameRecordRepo,
		HotTagRepo:     hotTagRepo,
		UserRepo:       userRepo,
		GameAdapter:    gameAdapter,
	}
	checkinSvc := &service.CheckinService{
		DB:          db,
		CheckinRepo: checkinRepo,
		UserRepo:    userRepo,
		CoinLogRepo: coinLogRepo,
	}
	userSvc := &service.UserService{
		UserRepo:       userRepo,
		GameRecordRepo: gameRecordRepo,
		CoinLogRepo:    coinLogRepo,
		FavoriteRepo:   favoriteRepo,
		GameRepo:       gameRepo,
	}
	notifSvc := &service.NotificationService{
		NotifRepo: notifRepo,
	}

	// 初始化 Handler
	handlers := &router.Handlers{
		Auth:         &handler.AuthHandler{Svc: authSvc},
		Home:         &handler.HomeHandler{Svc: homeSvc},
		Game:         &handler.GameHandler{Svc: gameSvc},
		Checkin:      &handler.CheckinHandler{Svc: checkinSvc},
		User:         &handler.UserHandler{Svc: userSvc},
		Notification: &handler.NotificationHandler{Svc: notifSvc},
	}

	// 启动 Gin
	gin.SetMode(config.C.Server.Mode)
	r := gin.New()
	router.Setup(r, db, logger, handlers)

	addr := fmt.Sprintf(":%d", config.C.Server.Port)
	logger.Info("服务启动", zap.String("addr", addr), zap.Bool("mock", config.C.Mock.Enabled))
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
