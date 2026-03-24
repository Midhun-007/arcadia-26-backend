package model

import (
	"gorm.io/gorm"
)

type ConstantType string

const (
	MiniconsInLineup                 ConstantType = "minicons_in_lineup"
	MatchmakingRankRange             ConstantType = "matchmaking_rank_range"
	MinTrophyGain                    ConstantType = "min_trophy_gain"
	TrophyGainRange                  ConstantType = "trophy_gain_range"
	TrophyDiffLoser                  ConstantType = "trophy_diff_loser"
	SurvivorTrophyRange              ConstantType = "survivor_trophy_range"
	DefaultTrophyCount               ConstantType = "default_trophy_count"
	SuccessiveDuplicateMatchLimit    ConstantType = "successive_duplicate_match_limit"
	DailyAttackLimit                 ConstantType = "daily_attack_limit"
	CoinLevelMultiplier              ConstantType = "coin_level_multiplier"
	CoinBaseCount                    ConstantType = "coin_base_count"
	LevelUpStatMultiplierNumerator   ConstantType = "level_up_stat_multiplier_numerator"
	LevelUpStatMultiplierDenominator ConstantType = "level_up_stat_multiplier_denominator"
	IsArenaOpen                      ConstantType = "is_arena_open"
	MaxMiniconLevel                  ConstantType = "max_minicon_level"
	MaxUnlockedMinicons              ConstantType = "max_unlocked_minicons"
	TypeMultiplierNumerator          ConstantType = "type_multiplier_numerator"
	TypeMultiplierDenominator        ConstantType = "type_multiplier_denominator"
	InitialFreeMiniconCount          ConstantType = "initial_free_minicon_count"
	InitialNormalMiniconCount        ConstantType = "initial_normal_minicon_count"
	DailyLoginBonus                  ConstantType = "daily_login_bonus"
	MinCoinGain                      ConstantType = "min_coin_gain"
	CoinGainRange                    ConstantType = "coin_gain_range"
	CoinBonusMultiplier              ConstantType = "coin_bonus_multiplier"
	CoinBonusRankLimit               ConstantType = "coin_bonus_rank_limit"
	DungeonDailyLimit                ConstantType = "dungeon_daily_limit"
)

type Constant struct {
	gorm.Model
	Name  ConstantType `gorm:"not null; unique; type:varchar(255);"`
	Value int          `gorm:"not null;"`
}
