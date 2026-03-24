package engine

import (
	"errors"
	"fmt"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func DungeonReward(db *gorm.DB, masterPlayerID uint, winnerID uint) ([]dto.CardRewardDTO, error) {
	var rewards []dto.CardRewardDTO

	err := db.Transaction(func(tx *gorm.DB) error {
		var dungeonMaster model.DungeonMaster
		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("RewardCard").
			First(&dungeonMaster, "user_id = ?", masterPlayerID).Error; err != nil {
			return err
		}

		var reward model.DungeonReward
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&reward, "dungeon_master_id = ? AND player_id = ?", dungeonMaster.ID, winnerID).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			reward = model.DungeonReward{
				DungeonMasterID: dungeonMaster.ID,
				PlayerID:        winnerID,
			}
			if err := tx.Create(&reward).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		cards, err := GetRandomSupportOrStrategyCards(tx)
		if err != nil {
			return err
		}

		for _, card := range cards {
			var owned model.OwnedCard
			err := tx.
				Where("player_id = ? AND card_id = ?", reward.PlayerID, card.ID).
				Preload("Card").
				First(&owned).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				if card.MaxCount >= 1 {
					if err := tx.Create(&model.OwnedCard{
						PlayerID: reward.PlayerID,
						CardID:   card.ID,
						Quantity: 1,
					}).Error; err != nil {
						return err
					}
					rewards = append(rewards, dto.CardRewardDTO{CardID: card.ID, Quantity: 1})
				}
				continue
			} else if err != nil {
				return err
			}

			if owned.Quantity < owned.Card.MaxCount {
				if err := tx.Model(&owned).Update("quantity", gorm.Expr("quantity + 1")).Error; err != nil {
					return err
				}
				rewards = append(rewards, dto.CardRewardDTO{CardID: card.ID, Quantity: 1})
			}
		}

		if !reward.CardObtained {
			var owned model.OwnedCard
			err := tx.
				Where("player_id = ? AND card_id = ?", reward.PlayerID, dungeonMaster.RewardCardID).
				Preload("Card").
				First(&owned).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				if dungeonMaster.RewardCard.MaxCount >= 1 {
					if err := tx.Create(&model.OwnedCard{
						PlayerID: reward.PlayerID,
						CardID:   dungeonMaster.RewardCardID,
						Quantity: 1,
					}).Error; err != nil {
						return err
					}
					rewards = append(rewards, dto.CardRewardDTO{CardID: dungeonMaster.RewardCardID, Quantity: 1})
				}
			} else if err == nil {
				if owned.Quantity < owned.Card.MaxCount {
					if err := tx.Model(&owned).Update("quantity", gorm.Expr("quantity + 1")).Error; err != nil {
						return err
					}
					rewards = append(rewards, dto.CardRewardDTO{CardID: dungeonMaster.RewardCardID, Quantity: 1})
				}
			} else {
				return err
			}

			if err := tx.Model(&reward).Update("card_obtained", true).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return rewards, nil
}

func GetRandomSupportOrStrategyCards(db *gorm.DB) ([]model.Card, error) {
	var rare []model.Card
	var commons []model.Card
	cardTypes := []core.CardType{core.SupportCard, core.StrategyCard}

	if err := db.Where("type IN ? AND rarity = ?", cardTypes, core.Rare).
		Order("RAND()").Limit(1).Find(&rare).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch rare cards: %w", err)
	}

	if err := db.Where("type IN ? AND rarity = ?", cardTypes, core.Common).
		Order("RAND()").Limit(2).Find(&commons).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch common cards: %w", err)
	}

	return append(rare, commons...), nil
}

func HandleGameOver(tx *gorm.DB, match *dto.Match, winnerID uint) error {
	var winnerTrophies uint
	var looserTrophies uint

	var p1 model.User
	var p2 model.User

	if err := tx.First(&p1, match.Player1ID).Error; err != nil {
		return err
	}

	if err := tx.First(&p2, match.Player2ID).Error; err != nil {
		return err
	}
	
	if winnerID != p1.ID && winnerID != p2.ID {
		return errors.New("invalid winner")
	}

	if match.Game.IsDungeon {
		delta := core.MatchTrophies
		if match.Player2ID == core.CentralDungeonID {
			delta = delta / 3
		}
		if winnerID == p1.ID {
			p1.Trophies += delta
			winnerTrophies = delta
			if p2.Trophies < delta {
				p2.Trophies = 0
				looserTrophies = p2.Trophies
			} else {
				p2.Trophies -= delta
				looserTrophies = delta
			}
		} else {
			p2.Trophies += delta
			winnerTrophies = delta
			if p1.Trophies < delta {
				p1.Trophies = 0
				looserTrophies = p1.Trophies
			} else {
				p1.Trophies -= delta
				looserTrophies = delta
			}
		}
		match.Game.GameOver.Trophies = delta

		winner, loser := match.Game.Player1, match.Game.Player2
		if winnerID == match.Player2ID {
			winner, loser = match.Game.Player2, match.Game.Player1
		}

		match.Game.GameOver.WinnerCoins = winner.Metadata.Prizes*core.CoinsPerPrize + core.BonusCoins
		match.Game.GameOver.LoserCoins = loser.Metadata.Prizes * core.CoinsPerPrize

		history := model.MatchHistory{
			Player1ID:      match.Player1ID,
			Player2ID:      match.Player2ID,
			Result:         0,
			MatchType:      match.MatchType,
			WinnerCoins:    match.Game.GameOver.WinnerCoins,
			LoserCoins:     match.Game.GameOver.LoserCoins,
			WinnerTrophies: winnerTrophies,
			LoserTrophies:  looserTrophies,
		}

		switch winnerID {
		case match.Player1ID:
			history.Result = 0
		case match.Player2ID:
			history.Result = 1
		default:
			return errors.New("invalid winner")
		}

		if err := tx.Create(&history).Error; err != nil {
			return err
		}

		if err := tx.Save(&p1).Error; err != nil {
			return err
		}
		if err := tx.Save(&p2).Error; err != nil {
			return err
		}
	}else{
		match.Game.GameOver.Trophies = 0
		match.Game.GameOver.WinnerCoins = 0
		match.Game.GameOver.LoserCoins = 0

		history := model.MatchHistory{
			Player1ID:      match.Player1ID,
			Player2ID:      match.Player2ID,
			Result:         0,
			MatchType:      match.MatchType,
			WinnerCoins:    0,
			LoserCoins:     0,
			WinnerTrophies: 0,
			LoserTrophies:  0,
		}

		switch winnerID {
		case match.Player1ID:
			history.Result = 0
		case match.Player2ID:
			history.Result = 1
		default:
			return errors.New("invalid winner")
		}

		if err := tx.Create(&history).Error; err != nil {
			return err
		}
	}
	return nil
}

func EndMatch(manager *dto.MatchManager, match *dto.Match, winnerID uint) error {
	db := database.GetDB()
	return db.Transaction(func(tx *gorm.DB) error {
		err := HandleGameOver(tx, match, winnerID)
		if err != nil {
			return err
		}

		rewards := []dto.CardRewardDTO{}
		if match.Game.IsDungeon {
			rewards, err = DungeonReward(tx, match.Player2ID, winnerID)
			if err != nil {
				return err
			}
		}
		match.Game.GameOver.Rewards = rewards
		return nil
	})
}
