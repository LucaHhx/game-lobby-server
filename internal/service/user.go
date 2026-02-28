package service

import (
	"game-lobby-server/internal/model"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/repository"
)

type UserService struct {
	UserRepo       *repository.UserRepo
	GameRecordRepo *repository.GameRecordRepo
	CoinLogRepo    *repository.CoinLogRepo
	FavoriteRepo   *repository.FavoriteRepo
	GameRepo       *repository.GameRepo
}

type GameRecordItem struct {
	ID           uint   `json:"id"`
	GameName     string `json:"game_name"`
	GameIcon     string `json:"game_icon"`
	ProviderName string `json:"provider_name"`
	BetAmount    int64  `json:"bet_amount"`
	WinAmount    int64  `json:"win_amount"`
	Status       int    `json:"status"`
	CreatedAt    string `json:"created_at"`
}

type CoinLogItem struct {
	ID           uint   `json:"id"`
	Type         int    `json:"type"`
	TypeLabel    string `json:"type_label"`
	Amount       int64  `json:"amount"`
	BalanceAfter int64  `json:"balance_after"`
	Remark       string `json:"remark"`
	CreatedAt    string `json:"created_at"`
}

type FavoriteItem struct {
	ID           uint   `json:"id"`
	GameID       uint   `json:"game_id"`
	GameName     string `json:"game_name"`
	GameIcon     string `json:"game_icon"`
	ProviderName string `json:"provider_name"`
	Category     string `json:"category"`
	CreatedAt    string `json:"created_at"`
}

func (s *UserService) GetProfile(userID uint) (*model.User, error) {
	user, err := s.UserRepo.FindByID(userID)
	if err != nil {
		return nil, pkg.ErrUserNotFound
	}
	return user, nil
}

func (s *UserService) UpdateProfile(userID uint, nickname, avatar string) (*model.User, error) {
	user, err := s.UserRepo.FindByID(userID)
	if err != nil {
		return nil, pkg.ErrUserNotFound
	}

	if nickname != "" {
		if len(nickname) < 2 || len(nickname) > 12 {
			return nil, pkg.ErrParam
		}
		if s.UserRepo.NicknameExists(nickname, userID) {
			return nil, pkg.ErrNicknameTaken
		}
		user.Nickname = nickname
	}
	if avatar != "" {
		user.Avatar = avatar
	}

	if err := s.UserRepo.Update(user); err != nil {
		return nil, pkg.ErrInternal
	}
	return user, nil
}

func (s *UserService) GetGameRecords(userID uint, page, pageSize int) ([]GameRecordItem, int64, error) {
	records, total, err := s.GameRecordRepo.ListByUser(userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	items := make([]GameRecordItem, 0, len(records))
	for _, r := range records {
		items = append(items, GameRecordItem{
			ID:           r.ID,
			GameName:     r.Game.Name,
			GameIcon:     r.Game.Icon,
			ProviderName: r.Game.Provider.Name,
			BetAmount:    r.BetAmount,
			WinAmount:    r.WinAmount,
			Status:       r.Status,
			CreatedAt:    r.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return items, total, nil
}

func (s *UserService) GetCoinLogs(userID uint, logType, page, pageSize int) ([]CoinLogItem, int64, error) {
	logs, total, err := s.CoinLogRepo.ListByUser(userID, logType, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	items := make([]CoinLogItem, 0, len(logs))
	for _, l := range logs {
		items = append(items, CoinLogItem{
			ID:           l.ID,
			Type:         l.Type,
			TypeLabel:    model.CoinLogTypeLabel(l.Type),
			Amount:       l.Amount,
			BalanceAfter: l.BalanceAfter,
			Remark:       l.Remark,
			CreatedAt:    l.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return items, total, nil
}

func (s *UserService) GetFavorites(userID uint, page, pageSize int) ([]FavoriteItem, int64, error) {
	favs, total, err := s.FavoriteRepo.ListByUser(userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	items := make([]FavoriteItem, 0, len(favs))
	for _, f := range favs {
		game, err := s.GameRepo.FindByID(f.GameID)
		if err != nil {
			continue
		}
		items = append(items, FavoriteItem{
			ID:           f.ID,
			GameID:       f.GameID,
			GameName:     game.Name,
			GameIcon:     game.Icon,
			ProviderName: game.Provider.Name,
			Category:     game.Category,
			CreatedAt:    f.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return items, total, nil
}

func (s *UserService) ToggleFavorite(userID, gameID uint) (bool, error) {
	// 验证游戏存在
	if _, err := s.GameRepo.FindByID(gameID); err != nil {
		return false, pkg.ErrGameNotFound
	}

	if s.FavoriteRepo.Exists(userID, gameID) {
		if err := s.FavoriteRepo.Remove(userID, gameID); err != nil {
			return false, pkg.ErrInternal
		}
		return false, nil
	}

	if err := s.FavoriteRepo.Add(userID, gameID); err != nil {
		return false, pkg.ErrInternal
	}
	return true, nil
}
