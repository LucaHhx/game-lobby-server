package service

import (
	"game-lobby-server/internal/mock"
	"game-lobby-server/internal/model"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/repository"
)

type GameService struct {
	GameRepo       *repository.GameRepo
	FavoriteRepo   *repository.FavoriteRepo
	GameRecordRepo *repository.GameRecordRepo
	HotTagRepo     *repository.HotSearchTagRepo
	UserRepo       *repository.UserRepo
	GameAdapter    mock.GameAdapter
}

type GameListItem struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Icon         string `json:"icon"`
	ProviderName string `json:"provider_name"`
	ProviderCode string `json:"provider_code"`
	Category     string `json:"category"`
	IsHot        bool   `json:"is_hot"`
	IsNew        bool   `json:"is_new"`
	IsFavorited  bool   `json:"is_favorited"`
}

type LaunchResult struct {
	GameURL      string `json:"game_url"`
	GameID       uint   `json:"game_id"`
	GameName     string `json:"game_name"`
	ProviderCode string `json:"provider_code"`
}

type GameDetail struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Icon         string `json:"icon"`
	ProviderName string `json:"provider_name"`
	ProviderCode string `json:"provider_code"`
	Category     string `json:"category"`
	IsHot        bool   `json:"is_hot"`
	IsNew        bool   `json:"is_new"`
	IsFavorited  bool   `json:"is_favorited"`
	Status       int    `json:"status"`
}

func (s *GameService) ListGames(category, providerCode string, page, pageSize int, userID uint) ([]GameListItem, int64, error) {
	games, total, err := s.GameRepo.List(category, providerCode, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var favIDs []uint
	if userID > 0 {
		favIDs = s.FavoriteRepo.GetUserFavoriteGameIDs(userID)
	}
	favSet := make(map[uint]bool)
	for _, id := range favIDs {
		favSet[id] = true
	}

	items := make([]GameListItem, 0, len(games))
	for _, g := range games {
		items = append(items, GameListItem{
			ID:           g.ID,
			Name:         g.Name,
			Icon:         g.Icon,
			ProviderName: g.Provider.Name,
			ProviderCode: g.Provider.Code,
			Category:     g.Category,
			IsHot:        g.IsHot,
			IsNew:        g.IsNew,
			IsFavorited:  favSet[g.ID],
		})
	}
	return items, total, nil
}

func (s *GameService) SearchGames(q string, page, pageSize int) ([]GameListItem, int64, error) {
	games, total, err := s.GameRepo.Search(q, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	items := make([]GameListItem, 0, len(games))
	for _, g := range games {
		items = append(items, GameListItem{
			ID:           g.ID,
			Name:         g.Name,
			Icon:         g.Icon,
			ProviderName: g.Provider.Name,
			ProviderCode: g.Provider.Code,
			Category:     g.Category,
			IsHot:        g.IsHot,
			IsNew:        g.IsNew,
		})
	}
	return items, total, nil
}

func (s *GameService) GetHotTags() ([]model.HotSearchTag, error) {
	return s.HotTagRepo.ListActive()
}

func (s *GameService) LaunchGame(userID, gameID uint) (*LaunchResult, error) {
	game, err := s.GameRepo.FindByID(gameID)
	if err != nil {
		return nil, pkg.ErrGameNotFound
	}
	if game.Status == 2 {
		return nil, pkg.ErrGameMaintenance
	}
	if game.Status != 1 {
		return nil, pkg.ErrGameNotFound
	}

	user, err := s.UserRepo.FindByID(userID)
	if err != nil {
		return nil, pkg.ErrUserNotFound
	}
	if user.CoinBalance <= 0 {
		return nil, pkg.ErrInsufficientCoin
	}

	gameURL, err := s.GameAdapter.LaunchGame(userID, game.Provider.Code)
	if err != nil {
		return nil, pkg.ErrInternal
	}

	// 创建游戏记录
	s.GameRecordRepo.Create(&model.GameRecord{
		UserID:       userID,
		GameID:       gameID,
		ProviderCode: game.Provider.Code,
		Status:       1,
	})

	return &LaunchResult{
		GameURL:      gameURL,
		GameID:       game.ID,
		GameName:     game.Name,
		ProviderCode: game.Provider.Code,
	}, nil
}

func (s *GameService) GetGame(gameID, userID uint) (*GameDetail, error) {
	game, err := s.GameRepo.FindByID(gameID)
	if err != nil {
		return nil, pkg.ErrGameNotFound
	}

	isFav := false
	if userID > 0 {
		isFav = s.FavoriteRepo.Exists(userID, gameID)
	}

	return &GameDetail{
		ID:           game.ID,
		Name:         game.Name,
		Icon:         game.Icon,
		ProviderName: game.Provider.Name,
		ProviderCode: game.Provider.Code,
		Category:     game.Category,
		IsHot:        game.IsHot,
		IsNew:        game.IsNew,
		IsFavorited:  isFav,
		Status:       game.Status,
	}, nil
}
