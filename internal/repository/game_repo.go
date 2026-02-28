package repository

import (
	"game-lobby-server/internal/model"

	"gorm.io/gorm"
)

type GameRepo struct {
	DB *gorm.DB
}

func (r *GameRepo) FindByID(id uint) (*model.Game, error) {
	var game model.Game
	err := r.DB.Preload("Provider").First(&game, id).Error
	if err != nil {
		return nil, err
	}
	return &game, nil
}

func (r *GameRepo) List(category, providerCode string, page, pageSize int) ([]model.Game, int64, error) {
	var games []model.Game
	var total int64

	q := r.DB.Model(&model.Game{}).Where("games.status = 1")
	if category != "" {
		q = q.Where("games.category = ?", category)
	}
	if providerCode != "" {
		q = q.Joins("JOIN game_providers ON game_providers.id = games.provider_id").
			Where("game_providers.code = ?", providerCode)
	}

	q.Count(&total)
	err := q.Preload("Provider").
		Order("games.sort_order ASC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&games).Error
	return games, total, err
}

func (r *GameRepo) Search(keyword string, page, pageSize int) ([]model.Game, int64, error) {
	var games []model.Game
	var total int64

	q := r.DB.Model(&model.Game{}).Where("status = 1 AND name LIKE ?", "%"+keyword+"%")
	q.Count(&total)
	err := q.Preload("Provider").
		Order("sort_order ASC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&games).Error
	return games, total, err
}

func (r *GameRepo) GetTrending(limit int) ([]model.Game, error) {
	var games []model.Game
	err := r.DB.Preload("Provider").
		Where("status = 1 AND is_hot = ?", true).
		Order("sort_order ASC").Limit(limit).
		Find(&games).Error
	return games, err
}

func (r *GameRepo) GetRecommended() ([]model.Game, error) {
	var games []model.Game
	err := r.DB.Preload("Provider").
		Where("status = 1 AND is_recommended = ?", true).
		Order("sort_order ASC").
		Find(&games).Error
	return games, err
}

// --- Provider ---

type ProviderRepo struct {
	DB *gorm.DB
}

func (r *ProviderRepo) ListActive() ([]model.GameProvider, error) {
	var providers []model.GameProvider
	err := r.DB.Where("status = 1").Order("sort_order ASC").Find(&providers).Error
	return providers, err
}

// --- Favorite ---

type FavoriteRepo struct {
	DB *gorm.DB
}

func (r *FavoriteRepo) Exists(userID, gameID uint) bool {
	var count int64
	r.DB.Model(&model.Favorite{}).Where("user_id = ? AND game_id = ?", userID, gameID).Count(&count)
	return count > 0
}

func (r *FavoriteRepo) Add(userID, gameID uint) error {
	return r.DB.Create(&model.Favorite{UserID: userID, GameID: gameID}).Error
}

func (r *FavoriteRepo) Remove(userID, gameID uint) error {
	return r.DB.Where("user_id = ? AND game_id = ?", userID, gameID).Delete(&model.Favorite{}).Error
}

func (r *FavoriteRepo) ListByUser(userID uint, page, pageSize int) ([]model.Favorite, int64, error) {
	var favs []model.Favorite
	var total int64

	q := r.DB.Model(&model.Favorite{}).Where("user_id = ?", userID)
	q.Count(&total)
	err := q.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&favs).Error
	return favs, total, err
}

func (r *FavoriteRepo) GetUserFavoriteGameIDs(userID uint) []uint {
	var ids []uint
	r.DB.Model(&model.Favorite{}).Where("user_id = ?", userID).Pluck("game_id", &ids)
	return ids
}

// --- GameRecord ---

type GameRecordRepo struct {
	DB *gorm.DB
}

func (r *GameRecordRepo) Create(record *model.GameRecord) error {
	return r.DB.Create(record).Error
}

func (r *GameRecordRepo) ListByUser(userID uint, page, pageSize int) ([]model.GameRecord, int64, error) {
	var records []model.GameRecord
	var total int64

	q := r.DB.Model(&model.GameRecord{}).Where("user_id = ?", userID)
	q.Count(&total)
	err := q.Preload("Game").Preload("Game.Provider").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&records).Error
	return records, total, err
}

func (r *GameRecordRepo) GetRecentWins(limit int) ([]model.GameRecord, error) {
	var records []model.GameRecord
	err := r.DB.Preload("Game").
		Where("status = 2 AND win_amount > bet_amount").
		Order("win_amount DESC").Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *GameRecordRepo) GetLatestBets(limit int) ([]model.GameRecord, error) {
	var records []model.GameRecord
	err := r.DB.Preload("Game").
		Where("status = 2").
		Order("created_at DESC").Limit(limit).
		Find(&records).Error
	return records, err
}

// --- HotSearchTag ---

type HotSearchTagRepo struct {
	DB *gorm.DB
}

func (r *HotSearchTagRepo) ListActive() ([]model.HotSearchTag, error) {
	var tags []model.HotSearchTag
	err := r.DB.Where("status = 1").Order("sort_order ASC").Find(&tags).Error
	return tags, err
}
