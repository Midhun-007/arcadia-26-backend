package core

import "math"

// Game Constants
const MaxMiniconSlots uint = 4
const MaxHandSize uint = 8
const ShieldBlockDamage int = 8
const MaxDeckSize uint = 25
const StartGameBoard uint = 2
const StartGameHand uint = 4

// Trophies
const DefaultTrophies uint = 100
const MatchTrophies uint = 30
const CentralDungeonID uint = 7

// Effects
const SuffocateDamage int = 8
const ShatterPercent float64 = 0.5
const ConfusePercent float64 = 0.35
const DeckLimit int = 5

// Bot
var MustPlay float64 = math.Inf(1)

const MinBotScore float64 = 10
const MaxBotEvents uint = 3

var TokenNames = []Minicon{Stormlet, Rubblette, RubblePaw, RubbleBeast}

// Coins
const CoinsPerPrize uint = 150
const BonusCoins uint = 300