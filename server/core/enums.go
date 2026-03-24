package core

// Game Enums

// Attacks
type AttackType string

const (
	PassiveAbility AttackType = "passive"
	BasicAttack    AttackType = "basic"
	AdvancedAttack AttackType = "advanced"
	EliteAttack    AttackType = "elite"
)

// Battle Details
type MatchType string

const (
	SinglePlayer MatchType = "SinglePlayer"
	MultiPlayer  MatchType = "MultiPlayer"
)

// Cards
type Rarity string
type CardType string

const (
	Common    Rarity = "common"
	Rare      Rarity = "rare"
	Legendary Rarity = "legendary"

	MiniconCard  CardType = "minicon"
	SupportCard  CardType = "support"
	StrategyCard CardType = "strategy"
)

// Elements
type ElementName string

const (
	Gust    ElementName = "gust"
	Geo     ElementName = "geo"
	Psychic ElementName = "psychic"
	Flame   ElementName = "flame"
)

// Minicons
type Minicon uint

const (
	// Gust Minicons
	Hurricanis Minicon = 1
	Breezix    Minicon = 2
	Stormage   Minicon = 3
	Stormlet   Minicon = 4

	// Geo Minicons
	Ruvalis     Minicon = 5
	Magnetide   Minicon = 6
	RubbleBeast Minicon = 7
	Rubblette   Minicon = 8
	RubblePaw   Minicon = 9

	// Psychic Minicons
	Psiwhisp Minicon = 10
	Astrolis Minicon = 11
	Cerebrix Minicon = 12

	// Flame Minicons
	Cinderling Minicon = 13
	Pyronix    Minicon = 14
)

// Hooks
type HookType string

const (
	AtTurnStart HookType = "AtTurnStart"
	OnCardDraw  HookType = "OnCardDraw"
	OnNoAttack  HookType = "OnNoAttack"
	AtTurnEnd   HookType = "AtTurnEnd"
	OnAnyDeath  HookType = "OnAnyDeath"
)

// Effects
type Effect string

const (
	Suffocate Effect = "Suffocate"
	Bind      Effect = "Bind"
	Shatter   Effect = "Shatter"
	Confuse   Effect = "Confuse"
	Runes     Effect = "Runes"
)

// TargetTypes
type TargetType string

const (
	CastDiscard TargetType = "CDis"
	CastDeck    TargetType = "CDeck"
	CastHand    TargetType = "CHand"
	CastBoard   TargetType = "CBoard"
	DefDiscard  TargetType = "DDis"
	DefBoard    TargetType = "DBoard"
)

// ActionTypes
type ActionType uint8

const (
	PlayCard  ActionType = 0
	UseAttack ActionType = 1
	EndTurn   ActionType = 2
	DoJob			ActionType = 3
	DoResign	ActionType = 4
)

type MarketCardPrice uint

const (
	PriceCommon    MarketCardPrice = 3000
	PriceRare      MarketCardPrice = 7500
	PriceLegendary MarketCardPrice = 20000
)
