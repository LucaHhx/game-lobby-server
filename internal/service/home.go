package service

import (
	"fmt"

	"game-lobby-server/internal/model"
	"game-lobby-server/internal/repository"
)

type HomeService struct {
	BannerRepo    *repository.BannerRepo
	GameRepo      *repository.GameRepo
	ProviderRepo  *repository.ProviderRepo
	GameRecordRepo *repository.GameRecordRepo
}

type GameItem struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Icon         string `json:"icon"`
	ProviderName string `json:"provider_name"`
	Category     string `json:"category"`
	IsHot        bool   `json:"is_hot"`
	IsNew        bool   `json:"is_new"`
}

type RecentWin struct {
	UserNickname string `json:"user_nickname"`
	UserAvatar   string `json:"user_avatar"`
	GameName     string `json:"game_name"`
	WinAmount    int64  `json:"win_amount"`
	Multiplier   string `json:"multiplier"`
	CreatedAt    string `json:"created_at"`
}

type LatestBet struct {
	UserNickname string `json:"user_nickname"`
	GameName     string `json:"game_name"`
	BetAmount    int64  `json:"bet_amount"`
	WinAmount    int64  `json:"win_amount"`
	Multiplier   string `json:"multiplier"`
	CreatedAt    string `json:"created_at"`
}

func (s *HomeService) GetBanners() ([]model.Banner, error) {
	return s.BannerRepo.ListActive()
}

func (s *HomeService) GetTrendingGames(limit int) ([]GameItem, error) {
	games, err := s.GameRepo.GetTrending(limit)
	if err != nil {
		return nil, err
	}
	return toGameItems(games), nil
}

func (s *HomeService) GetRecentWins(limit int) ([]RecentWin, error) {
	records, err := s.GameRecordRepo.GetRecentWins(limit)
	if err != nil {
		return nil, err
	}
	var wins []RecentWin
	for _, r := range records {
		mult := "0x"
		if r.BetAmount > 0 {
			mult = fmt.Sprintf("%.0fx", float64(r.WinAmount)/float64(r.BetAmount))
		}
		wins = append(wins, RecentWin{
			UserNickname: fmt.Sprintf("Player%04d", r.UserID),
			UserAvatar:   fmt.Sprintf("preset_%02d", (r.UserID%12)+1),
			GameName:     r.Game.Name,
			WinAmount:    r.WinAmount,
			Multiplier:   mult,
			CreatedAt:    r.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return wins, nil
}

func (s *HomeService) GetLatestBets(limit int) ([]LatestBet, error) {
	records, err := s.GameRecordRepo.GetLatestBets(limit)
	if err != nil {
		return nil, err
	}
	var bets []LatestBet
	for _, r := range records {
		mult := "0x"
		if r.BetAmount > 0 {
			mult = fmt.Sprintf("%.1fx", float64(r.WinAmount)/float64(r.BetAmount))
		}
		bets = append(bets, LatestBet{
			UserNickname: fmt.Sprintf("Player%04d", r.UserID),
			GameName:     r.Game.Name,
			BetAmount:    r.BetAmount,
			WinAmount:    r.WinAmount,
			Multiplier:   mult,
			CreatedAt:    r.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return bets, nil
}

func (s *HomeService) GetProviders() ([]model.GameProvider, error) {
	return s.ProviderRepo.ListActive()
}

func (s *HomeService) GetSelections() ([]GameItem, error) {
	games, err := s.GameRepo.GetRecommended()
	if err != nil {
		return nil, err
	}
	return toGameItems(games), nil
}

func toGameItems(games []model.Game) []GameItem {
	items := make([]GameItem, 0, len(games))
	for _, g := range games {
		items = append(items, GameItem{
			ID:           g.ID,
			Name:         g.Name,
			Icon:         g.Icon,
			ProviderName: g.Provider.Name,
			Category:     g.Category,
			IsHot:        g.IsHot,
			IsNew:        g.IsNew,
		})
	}
	return items
}
