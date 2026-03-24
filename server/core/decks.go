package core

type DeckInfo struct {
	Name  string
	Cards map[uint]uint
}

// GustRunner: Aerial Dominance and Speed
var GustRunner map[uint]uint = map[uint]uint{
	// Minicons (5)
	1: 2, // Hurricanis
	2: 2, // Breezix
	6: 1, // Magnetide

	// Strategy (8)
	18: 2, // False Initiative - Rare
	19: 2, // Recharge Pulse - Rare
	17: 2, // Reconstruct Sequence
	23: 2, // Turn-Skip Tether

	// Support (12)
	47: 2, // Breezix’s Whispers - Rare
	44: 3, // Breath of the Sky
	48: 3, // Call for Stormlet
	45: 2, // Windward Guard
	46: 2, // Eye of the Storm
}

// MindDraw: Psychic Control and Card Flow
var MindDraw map[uint]uint = map[uint]uint{
	// Minicons (5)
	11: 2, // Astrolis
	6:  2, // Magnetide
	2:  1, // Breezix

	// Strategy (7)
	20: 2, // Momentum Siphon - Rare
	17: 2, // Reconstruct Sequence
	25: 2, // Gambler’s Sequence
	16: 1, // Pivot Formation

	// Support (13)
	57: 2, // Astrolis’ Insight - Rare
	38: 2, // Swirls in the Mind - Rare
	54: 3, // Mindward Revival
	55: 3, // Psiwhisp’s Shroud
	56: 3, // Mind Spark
}

// BlazeRunner: Aggressive Burn and Flame Synergy
var BlazeRunner map[uint]uint = map[uint]uint{
	// Minicons (5)
	62: 2, // Cinderling
	63: 2, // Pyronix
	1:  1, // Hurricanis

	// Strategy (8)
	19: 2, // Recharge Pulse - Rare
	18: 2, // False Initiative - Rare
	16: 2, // Pivot Formation
	14: 2, // Countermind Gambit

	// Support (12)
	61: 2, // Infernal Vision - Rare
	58: 3, // Burning Rejuvenation
	59: 3, // Blazing Aegis
	60: 3, // Flame Surge
	32: 1, // Charge Boost
}

var StarterDecks = []DeckInfo{
	{Name: "GustRunner", Cards: GustRunner},
	{Name: "MindDraw", Cards: MindDraw},
	{Name: "BlazeRunner", Cards: BlazeRunner},
}

// GustMaster (User 1)
var GustMaster map[uint]uint = map[uint]uint{
	// Minicons (5)
	1: 2, // Hurricanis
	2: 2, // Breezix
	3: 1, // Stormage - Rare

	// Strategy (6)
	17: 1, // Reconstruct Sequence
	19: 2, // Recharge Pulse - Rare
	23: 2, // Turn-Skip Tether
	20: 1, // Momentum Siphon - Rare

	// Support (14)
	44: 3, // Breath of the Sky
	45: 3, // Windward Guard
	46: 2, // Eye of the Storm
	47: 3, // Breezix’s Whispers - Rare
	48: 3, // Call for Stormlet
}

// GeoMaster (User 3)
var GeoMaster map[uint]uint = map[uint]uint{
	// Minicons (5)
	5: 2, // Ruvalis - Rare
	6: 2, // Magnetide
	7: 1, // RubbleBeast - Legendary

	// Strategy (5)
	28: 1, // Erosion Ritual - Legendary
	16: 1, // Pivot Formation
	14: 1, // Countermind Gambit
	25: 2, // Gambler’s Sequence

	// Support (15)
	49: 3, // Stoneheart Mend
	50: 3, // Earthly Defense
	51: 3, // Ruvalis’ Runes
	52: 3, // Magnetide’s Magnet - Rare
	53: 3, // Call for Rubblette
}

// PsychicMaster (User 2)
var PsychicMaster map[uint]uint = map[uint]uint{
	// Minicons (5)
	10: 2, // Psiwhisp - Rare
	11: 2, // Astrolis
	12: 1, // Cerebrix - Rare

	// Strategy (8)
	20: 2, // Momentum Siphon - Rare
	25: 2, // Gambler’s Sequence
	26: 2, // Astrological Drift - Legendary
	15: 2, // Mystic Exchange - Legendary

	// Support (12)
	54: 3, // Mindward Revival
	55: 3, // Psiwhisp’s Shroud
	56: 3, // Mind Spark
	57: 3, // Astrolis’ Insight - Rare
}

// FlameMaster (User 4)
var FlameMaster map[uint]uint = map[uint]uint{
	// Minicons (5)
	62: 2, // Cinderling
	63: 2, // Pyronix
	6:  1, // Magnetide

	// Strategy (7)
	21: 1, // Dumpster Diving - Rare
	18: 1, // False Initiative - Rare
	16: 2, // Pivot Formation
	25: 1, // Gambler’s Sequence
	14: 1, // Countermind Gambit
	28: 1, // Erosion Ritual - Legendary

	// Support (13)
	58: 3, // Burning Rejuvenation
	59: 3, // Blazing Aegis
	60: 3, // Flame Surge
	61: 3, // Infernal Vision - Rare
	31: 1, // Shielding Barrier
}

// DraconisMaster (User 5)
var DraconisMaster map[uint]uint = map[uint]uint{
	// Minicons (5)
	1:  2, // Hurricanis
	2:  2, // Breezix
	10: 1, // Psiwhisp - Rare

	// Strategy (8)
	14: 2, // Countermind Gambit
	25: 2, // Gambler’s Sequence
	17: 2, // Reconstruct Sequence
	23: 2, // Turn-Skip Tether

	// Support (12)
	37: 3, // Brittle Force
	29: 3, // Healing Wave
	33: 3, // Quick Draw
	40: 3, // Gentle Dispel
}

var DungeonDecks = []DeckInfo{
	{Name: "GustMaster", Cards: GustMaster},
	{Name: "PsychicMaster", Cards: PsychicMaster},
	{Name: "GeoMaster", Cards: GeoMaster},
	{Name: "FlameMaster", Cards: FlameMaster},
	{Name: "DraconisMaster", Cards: DraconisMaster},
}
