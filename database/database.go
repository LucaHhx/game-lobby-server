package database

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"game-lobby-server/config"
	"game-lobby-server/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init() (*gorm.DB, error) {
	// 确保数据目录存在
	dir := filepath.Dir(config.C.Database.DSN)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	db, err := gorm.Open(sqlite.Open(config.C.Database.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(
		&model.User{},
		&model.OTPCode{},
		&model.TokenBlacklist{},
		&model.GameProvider{},
		&model.Game{},
		&model.Banner{},
		&model.Checkin{},
		&model.CoinLog{},
		&model.Favorite{},
		&model.GameRecord{},
		&model.Notification{},
		&model.HotSearchTag{},
	); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	return db, nil
}

func Seed(db *gorm.DB) {
	// 检查是否已有数据
	var count int64
	db.Model(&model.GameProvider{}).Count(&count)
	if count > 0 {
		return
	}

	// 游戏厂商
	providers := []model.GameProvider{
		{Name: "JILI", Code: "jili", Logo: "/assets/providers/jili.png", Status: 1, SortOrder: 1},
		{Name: "PG Soft", Code: "pg", Logo: "/assets/providers/pg.png", Status: 1, SortOrder: 2},
		{Name: "JDB", Code: "jdb", Logo: "/assets/providers/jdb.png", Status: 1, SortOrder: 3},
	}
	db.Create(&providers)

	// 游戏
	games := []model.Game{
		// JILI
		{ProviderID: 1, Name: "Fortune Gems", Icon: "/assets/games/fortune-gems.jpg", Category: "slots", Status: 1, SortOrder: 1, IsHot: true, IsRecommended: true},
		{ProviderID: 1, Name: "Super Ace", Icon: "/assets/games/super-ace.jpg", Category: "slots", Status: 1, SortOrder: 2, IsHot: true},
		{ProviderID: 1, Name: "Money Coming", Icon: "/assets/games/money-coming.jpg", Category: "slots", Status: 1, SortOrder: 3, IsRecommended: true},
		{ProviderID: 1, Name: "Golden Empire", Icon: "/assets/games/golden-empire.jpg", Category: "slots", Status: 1, SortOrder: 4, IsNew: true},
		{ProviderID: 1, Name: "Lucky Goldbricks", Icon: "/assets/games/lucky-goldbricks.jpg", Category: "slots", Status: 1, SortOrder: 5},
		{ProviderID: 1, Name: "Crazy 777", Icon: "/assets/games/crazy-777.jpg", Category: "slots", Status: 1, SortOrder: 6, IsHot: true},
		{ProviderID: 1, Name: "Dragon Treasure", Icon: "/assets/games/dragon-treasure.jpg", Category: "slots", Status: 1, SortOrder: 7, IsRecommended: true},
		{ProviderID: 1, Name: "Mega Ace", Icon: "/assets/games/mega-ace.jpg", Category: "slots", Status: 1, SortOrder: 8, IsNew: true},
		{ProviderID: 1, Name: "Wild Ace", Icon: "/assets/games/wild-ace.jpg", Category: "slots", Status: 1, SortOrder: 9},
		{ProviderID: 1, Name: "Fortune Tree", Icon: "/assets/games/fortune-tree.jpg", Category: "slots", Status: 1, SortOrder: 10, IsRecommended: true},
		// PG
		{ProviderID: 2, Name: "Mahjong Ways", Icon: "/assets/games/mahjong-ways.jpg", Category: "slots", Status: 1, SortOrder: 11, IsHot: true},
		{ProviderID: 2, Name: "Ways of Qilin", Icon: "/assets/games/ways-of-qilin.jpg", Category: "slots", Status: 1, SortOrder: 12, IsRecommended: true},
		{ProviderID: 2, Name: "Lucky Neko", Icon: "/assets/games/lucky-neko.jpg", Category: "slots", Status: 1, SortOrder: 13},
		{ProviderID: 2, Name: "Treasures of Aztec", Icon: "/assets/games/treasures-of-aztec.jpg", Category: "slots", Status: 1, SortOrder: 14, IsNew: true},
		{ProviderID: 2, Name: "Wild Bounty", Icon: "/assets/games/wild-bounty.jpg", Category: "slots", Status: 1, SortOrder: 15},
		{ProviderID: 2, Name: "Candy Bonanza", Icon: "/assets/games/candy-bonanza.jpg", Category: "slots", Status: 1, SortOrder: 16, IsHot: true},
		{ProviderID: 2, Name: "Dragon Hatch", Icon: "/assets/games/dragon-hatch.jpg", Category: "slots", Status: 1, SortOrder: 17, IsRecommended: true},
		{ProviderID: 2, Name: "Ganesha Gold", Icon: "/assets/games/ganesha-gold.jpg", Category: "slots", Status: 1, SortOrder: 18},
		{ProviderID: 2, Name: "Phoenix Rises", Icon: "/assets/games/phoenix-rises.jpg", Category: "slots", Status: 1, SortOrder: 19, IsNew: true},
		{ProviderID: 2, Name: "Bikini Paradise", Icon: "/assets/games/bikini-paradise.jpg", Category: "slots", Status: 1, SortOrder: 20},
		// JDB
		{ProviderID: 3, Name: "Olympus Glory", Icon: "/assets/games/olympus-glory.jpg", Category: "slots", Status: 1, SortOrder: 21, IsHot: true},
		{ProviderID: 3, Name: "Dragon King", Icon: "/assets/games/dragon-king.jpg", Category: "slots", Status: 1, SortOrder: 22, IsRecommended: true},
		{ProviderID: 3, Name: "Gold Rush", Icon: "/assets/games/gold-rush.jpg", Category: "slots", Status: 1, SortOrder: 23},
		{ProviderID: 3, Name: "Lucky Diamond", Icon: "/assets/games/lucky-diamond.jpg", Category: "slots", Status: 1, SortOrder: 24, IsNew: true},
		{ProviderID: 3, Name: "Treasure Bowl", Icon: "/assets/games/treasure-bowl.jpg", Category: "slots", Status: 1, SortOrder: 25},
		{ProviderID: 3, Name: "Flirting Scholar", Icon: "/assets/games/flirting-scholar.jpg", Category: "slots", Status: 1, SortOrder: 26, IsHot: true},
		{ProviderID: 3, Name: "Fortune Panda", Icon: "/assets/games/fortune-panda.jpg", Category: "slots", Status: 1, SortOrder: 27, IsRecommended: true},
		{ProviderID: 3, Name: "Monkey King", Icon: "/assets/games/monkey-king.jpg", Category: "slots", Status: 1, SortOrder: 28},
		{ProviderID: 3, Name: "Golden Rooster", Icon: "/assets/games/golden-rooster.jpg", Category: "slots", Status: 1, SortOrder: 29, IsNew: true},
		{ProviderID: 3, Name: "Fishing God", Icon: "/assets/games/fishing-god.jpg", Category: "slots", Status: 1, SortOrder: 30},
	}
	db.Create(&games)

	// Banner
	now := time.Now()
	future := now.AddDate(1, 0, 0)
	banners := []model.Banner{
		{Title: "每日签到领10万金币", ImageURL: "/assets/banners/checkin.jpg", LinkType: 2, LinkValue: "/checkin", SortOrder: 1, Status: 1, StartAt: &now, EndAt: &future},
		{Title: "新游戏上线", ImageURL: "/assets/banners/new-games.jpg", LinkType: 4, LinkValue: "", SortOrder: 2, Status: 1, StartAt: &now, EndAt: &future},
		{Title: "注册送5万金币", ImageURL: "/assets/banners/register.jpg", LinkType: 4, LinkValue: "", SortOrder: 3, Status: 1, StartAt: &now, EndAt: &future},
	}
	db.Create(&banners)

	// 热门搜索标签
	tags := []model.HotSearchTag{
		{Name: "Fortune", SortOrder: 1, Status: 1},
		{Name: "Dragon", SortOrder: 2, Status: 1},
		{Name: "Lucky", SortOrder: 3, Status: 1},
		{Name: "Gold", SortOrder: 4, Status: 1},
		{Name: "Mega", SortOrder: 5, Status: 1},
		{Name: "Wild", SortOrder: 6, Status: 1},
	}
	db.Create(&tags)
}
