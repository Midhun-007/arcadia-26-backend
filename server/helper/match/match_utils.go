package match

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

// FindOpponent searches for a suitable opponent within a trophy range
func FindOpponent(db *gorm.DB, currentUser *model.User) (*model.User, error) {
	eloRange := 100
	maxRange := 1000
	step := 50

	var opponent model.User
	var err error

	// Iterative search with increasing range
	for eloRange <= maxRange {
		err = db.
			Where("id != ?", currentUser.ID).
			Where("ABS(trophies - ?) <= ?", currentUser.Trophies, eloRange).
			Order("RAND()").
			Limit(1).
			First(&opponent).Error

		if err == nil {
			return &opponent, nil
		}
		eloRange += step
	}

	return nil, errors.New("no suitable opponent found")
}
