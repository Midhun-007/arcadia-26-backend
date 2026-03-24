package controller

import (
	"time"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
)

func SettleExpiredAuctions() {
	now := time.Now().Unix()
	db := database.GetDB()
	log := utils.GetFunctionLogger("SettleExpiredAuctions")

	var auctions []model.Auction
	db.Where("status = ? AND expiry_time <= ?", model.Ongoing, now).
		Find(&auctions)

	for _, a := range auctions {

		if err := db.Transaction(func(tx *gorm.DB) error {

			var auction model.Auction
			if err := tx.
				Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&auction, a.ID).Error; err != nil {
				return err
			}

			var oc model.OwnedCard
			if err := tx.Unscoped().
				First(&oc, auction.OwnedCardID).Error; err != nil {
				return err
			}
			cardID := oc.CardID

			if auction.CurrentBuyerID == 0 {

				var existing model.OwnedCard
				err := tx.Where(
					"player_id = ? AND card_id = ?",
					auction.SellerID,
					cardID,
				).First(&existing).Error

				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						if err := tx.Create(&model.OwnedCard{
							PlayerID: auction.SellerID,
							CardID:   cardID,
							Quantity: 1,
						}).Error; err != nil {
							return err
						}
					} else {
						return err
					}
				} else {
					existing.Quantity++
					if err := tx.Save(&existing).Error; err != nil {
						return err
					}
				}

				auction.Status = model.Expired
				return tx.Save(&auction).Error
			}

			var seller model.User
			if err := tx.
				Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&seller, auction.SellerID).Error; err != nil {
				return err
			}

			seller.Coins += auction.CurrentPrice
			if err := tx.Save(&seller).Error; err != nil {
				return err
			}

			var buyerCard model.OwnedCard
			err := tx.Where(
				"player_id = ? AND card_id = ?",
				auction.CurrentBuyerID,
				cardID,
			).First(&buyerCard).Error

			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					if err := tx.Create(&model.OwnedCard{
						PlayerID: auction.CurrentBuyerID,
						CardID:   cardID,
						Quantity: 1,
					}).Error; err != nil {
						return err
					}
				} else {
					return err
				}
			} else {
				buyerCard.Quantity++
				if err := tx.Save(&buyerCard).Error; err != nil {
					return err
				}
			}

			auction.Status = model.Sold
			return tx.Save(&auction).Error

		}); err != nil {
			log.Errorf("failed to settle auction %d: %v", a.ID, err)
		}
	}
}
