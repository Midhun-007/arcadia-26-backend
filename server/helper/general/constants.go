package helper

import (
	"errors"
	"fmt"

	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"gorm.io/gorm"
)

var miniconsInLineup int
var matchmakingRankRange int
var minTrophyGain int
var trophyGainRange int
var trophyDiffLoser int
var survivorTrophyRange int
var defaultTrophyCount int
var successiveDuplicateMatchLimit int
var dailyAttackLimit int
var coinLevelMultiplier int
var coinBaseCount int
var levelUpStatMultiplierNumerator int
var levelUpStatMultiplierDenominator int
var isArenaOpen int
var maxMiniconLevel int
var maxUnlockedMinicons int
var typeMultiplierNumerator int
var typeMultiplierDenominator int
var initialFreeMiniconCount int
var initialNormalMiniconCount int
var dailyLoginBonus int
var coinGainRange int
var minCoinGain int
var coinBonusMultiplier int
var coinBonusRankLimit int
var dungeonDailyLimit int

func InitConstants(tx *gorm.DB) (err error) {

	var log = utils.GetFunctionLogger("InitConstants")

	var allConstants []model.Constant

	if err := tx.Find(&allConstants).Error; err != nil {
		log.Error(err)
		return errors.New("error fetching all constants")
	}

	for _, constant := range allConstants {
		switch constant.Name {
		case model.MiniconsInLineup:
			miniconsInLineup = constant.Value
		case model.MatchmakingRankRange:
			matchmakingRankRange = constant.Value
		case model.MinTrophyGain:
			minTrophyGain = constant.Value
		case model.TrophyGainRange:
			trophyGainRange = constant.Value
		case model.TrophyDiffLoser:
			trophyDiffLoser = constant.Value
		case model.SurvivorTrophyRange:
			survivorTrophyRange = constant.Value
		case model.DefaultTrophyCount:
			defaultTrophyCount = constant.Value
		case model.SuccessiveDuplicateMatchLimit:
			successiveDuplicateMatchLimit = constant.Value
		case model.DailyAttackLimit:
			dailyAttackLimit = constant.Value
		case model.CoinLevelMultiplier:
			coinLevelMultiplier = constant.Value
		case model.CoinBaseCount:
			coinBaseCount = constant.Value
		case model.LevelUpStatMultiplierNumerator:
			levelUpStatMultiplierNumerator = constant.Value
		case model.LevelUpStatMultiplierDenominator:
			levelUpStatMultiplierDenominator = constant.Value
		case model.IsArenaOpen:
			isArenaOpen = constant.Value
		case model.MaxMiniconLevel:
			maxMiniconLevel = constant.Value
		case model.MaxUnlockedMinicons:
			maxUnlockedMinicons = constant.Value
		case model.TypeMultiplierNumerator:
			typeMultiplierNumerator = constant.Value
		case model.TypeMultiplierDenominator:
			typeMultiplierDenominator = constant.Value
		case model.InitialFreeMiniconCount:
			initialFreeMiniconCount = constant.Value
		case model.InitialNormalMiniconCount:
			initialNormalMiniconCount = constant.Value
		case model.DailyLoginBonus:
			dailyLoginBonus = constant.Value
		case model.CoinGainRange:
			coinGainRange = constant.Value
		case model.MinCoinGain:
			minCoinGain = constant.Value
		case model.CoinBonusMultiplier:
			coinBonusMultiplier = constant.Value
		case model.CoinBonusRankLimit:
			coinBonusRankLimit = constant.Value
		case model.DungeonDailyLimit:
			dungeonDailyLimit = constant.Value
		default:
			log.Error(fmt.Sprintf("Unassigned Constant %s : %d", constant.Name, constant.Value))
		}
	}

	log.Info("Constants Fetched!")
	return nil
}

func GetConstant(constName model.ConstantType) (constValue int, err error) {

	var log = utils.GetFunctionLogger("GetConstant")

	switch constName {

	case model.MiniconsInLineup:
		return miniconsInLineup, nil
	case model.MatchmakingRankRange:
		return matchmakingRankRange, nil
	case model.MinTrophyGain:
		return minTrophyGain, nil
	case model.TrophyGainRange:
		return trophyGainRange, nil
	case model.TrophyDiffLoser:
		return trophyDiffLoser, nil
	case model.SurvivorTrophyRange:
		return survivorTrophyRange, nil
	case model.DefaultTrophyCount:
		return defaultTrophyCount, nil
	case model.SuccessiveDuplicateMatchLimit:
		return successiveDuplicateMatchLimit, nil
	case model.DailyAttackLimit:
		return dailyAttackLimit, nil
	case model.CoinLevelMultiplier:
		return coinLevelMultiplier, nil
	case model.CoinBaseCount:
		return coinBaseCount, nil
	case model.LevelUpStatMultiplierNumerator:
		return levelUpStatMultiplierNumerator, nil
	case model.LevelUpStatMultiplierDenominator:
		return levelUpStatMultiplierDenominator, nil
	case model.IsArenaOpen:
		return isArenaOpen, nil
	case model.MaxMiniconLevel:
		return maxMiniconLevel, nil
	case model.MaxUnlockedMinicons:
		return maxUnlockedMinicons, nil
	case model.TypeMultiplierNumerator:
		return typeMultiplierNumerator, nil
	case model.TypeMultiplierDenominator:
		return typeMultiplierDenominator, nil
	case model.InitialFreeMiniconCount:
		return initialFreeMiniconCount, nil
	case model.InitialNormalMiniconCount:
		return initialNormalMiniconCount, nil
	case model.DailyLoginBonus:
		return dailyLoginBonus, nil
	case model.CoinGainRange:
		return coinGainRange, nil
	case model.MinCoinGain:
		return minCoinGain, nil
	case model.CoinBonusMultiplier:
		return coinBonusMultiplier, nil
	case model.CoinBonusRankLimit:
		return coinBonusRankLimit, nil
	case model.DungeonDailyLimit:
		return dungeonDailyLimit, nil
	}

	log.Error("Attempted to fetch invalid constant")
	errMessage := fmt.Sprintf("Attempted to fetch invalid constant %s", constName)
	return -1, errors.New(errMessage)
}
