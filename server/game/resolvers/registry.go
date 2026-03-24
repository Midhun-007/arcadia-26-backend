package resolvers

import (
	"math"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/utils"

	"github.com/delta/arcadia-backend-v2/server/game/hooks"

	"github.com/delta/arcadia-backend-v2/server/game/resolvers/abilities"
	"github.com/delta/arcadia-backend-v2/server/game/resolvers/attacks"
	"github.com/delta/arcadia-backend-v2/server/game/resolvers/strategy"
	"github.com/delta/arcadia-backend-v2/server/game/resolvers/support"
)

// Registry :- Registry[CardName](CreateEvent(...))
var AttackRegistry = dto.Registry {
	// Attacks

	// Gust Minicons
	3:	attacks.WindUpPunch(2, 20, 1),
	4:  attacks.TempestBreaker(4, 40, 20),
	6:	attacks.SwiftStrike(0, 12),
	7:	attacks.SuffocatingGust(2, 25, 2),
	8:	attacks.StormageBeckoning(0, 1),
	9:	attacks.CommandStormlets(3, 25, 10),
	10:	attacks.CycloneFury(2, 12),
	11:	attacks.RumblingSky(1, 10),

	// Geo Minicons
	12:	attacks.StoneBind(1, 12, core.Bind, 1),
	13:	attacks.GeodeShatter(3, 30, core.Shatter, 2, 1),
	14:	attacks.RunesOfJudgement(1, core.Runes, 2),
	16:	attacks.MagneticDraw(1, 10, 1),
	17:	attacks.MagneticFlow(3, 20, 1, 1, 1),
	19:	attacks.RubbleAid(2, 6, 1),
	20:	attacks.RiseOfTheEarthborns(4),
	23:	attacks.StoneSwipe(1, 15),
	24:	attacks.CoreAwakening(3, 50),

	// Psychic Minicons
	26:	attacks.DisruptingPulse(1, core.Confuse, 1, 1),
	27:	attacks.ThoughtTransfer(2, 1),
	29:	attacks.ThoughtSpark(1, 1, 10),
	30:	attacks.CognitiveSurge(4),
	32:	attacks.PsionicLance(1, 10),
	33:	attacks.HierophantSpell(4, 8),

	35: attacks.Singe(1, 12),
	36: attacks.EmberFlare(3, 25, 2),

	38: attacks.EmberScratch(1, 10, 18),
	39: attacks.BlazingTrail(3, 25, 15),
}

var CardRegistry = dto.Registry {
	// Strategy Cards

	// Draw
	15:	strategy.MysticExchange(),
	17:	strategy.ReconstructSequence(2, 3),
	20:	strategy.StratHooks(core.OnCardDraw, abilities.GiveCharge(1), 1),
	21:	strategy.DumpsterDiving(1),
	25:	strategy.GamblersSequence(3, 1),
	26:	strategy.AstrologicalDrift(),

	// Charge
	14: strategy.CountermindGambit(0.5, 1, 1),
	19: strategy.RechargePulse(1),
	23: strategy.TurnSkipTether(4),
	
	// Minicon
	28:	strategy.SacrificeFillBoard(1, core.Rubblette),

	// Attacks
	16:	strategy.PivotFormation(8),
	18:	strategy.FalseInitiative(2),

	// Support Cards

	// Health
	29:	support.GenericHeal(10, 1),
	30:	support.GenericHeal(15, 1),
	41:	support.GenericHeal(8, 2),
	43: support.ConditionalHeal(5, 25, 1),
	44:	support.ElementalHeal(core.Gust, 15, 1),
	49:	support.ElementalHeal(core.Geo, 15, 1),
	54:	support.ElementalHeal(core.Psychic, 15, 1),
	58: support.ElementalHeal(core.Flame, 15, 1),

	// Charge
	32:	support.GenericCharge(1, 1),
	39:	support.RemoveCharge(1, 1),
	46:	support.ElementalCharge(core.Gust, 2, 1),
	51:	support.ElementalCharge(core.Geo, 2, 1),
	56:	support.ElementalCharge(core.Psychic, 2, 1),
	60:	support.ElementalCharge(core.Flame, 2, 1),

	// Shield
	31:	support.GenericShield(1, 1),
	35:	support.ElementalResonance(1),
	45:	support.ElementalShield(core.Gust, 2, 1),
	50:	support.ElementalShield(core.Geo, 2, 1),
	55:	support.ElementalShield(core.Psychic, 2, 1),
	59:	support.ElementalShield(core.Flame, 2, 1),

	// Draw
	33:	support.GenericDraw(1),
	47:	support.ElementalDraw(core.Gust, 2, 2),
	52:	support.ElementalDraw(core.Geo, 2, 2),
	57:	support.ElementalDraw(core.Psychic, 2, 2),
	61:	support.ElementalDraw(core.Flame, 2, 2),

	// Effect
	36:	support.RemoveAllEffects(1),
	37:	support.GiveEffect(core.Shatter, 1, 1),
	38:	support.GiveEffect(core.Confuse, 1, 2),
	40:	support.RemoveRandomEffect(1, 1),

	// Retreat
	34:	support.QuickRetreat(1),

	// Summon
	48:	support.CreateTokens(core.Stormlet, 1),
	53:	support.CreateTokens(core.Rubblette, 1),
}

// Initialise Registry for Bridge Resolvers
func InitRegistry() {
	CardRegistry[24] = TimeSplit(1, 3)
}

// Register Minicons on Server Start
func RegisterHooks() {

	// Gust Minicons
	// Cyclone Core
	hooks.Register(core.Hurricanis, core.OnNoAttack, 
		abilities.GainCharge(1), 1)

	// Soothing Gale
	hooks.Register(core.Breezix, core.OnAnyDeath,
		abilities.FriendlyRestoreHealth(5), uint(math.Inf(1)))

	// Geo Minicons
	// Polarity Field
	hooks.Register(core.Magnetide, core.AtTurnStart, 
		abilities.ConditionalGetShield(10, 1), 1)

	// CrumbleBorn
	hooks.Register(core.RubbleBeast, core.AtTurnStart, 
		attacks.CrumbleBorn(0, 1), 1)

	// Pebble Poke
	hooks.Register(core.Rubblette, core.AtTurnEnd,
		abilities.AttackRandomMinicon(5, 1), 1)

	// Psychic Minicons
	// Psychic Flow
	hooks.Register(core.Psiwhisp, core.AtTurnStart,
		abilities.GiveCharge(1), 1)

	// Mind's Eye
	hooks.Register(core.Astrolis, core.AtTurnEnd,
		abilities.IncreaseHandSize(1), 1)

	// Focused Draw
	hooks.Register(core.Cerebrix, core.OnCardDraw, 
		abilities.GainCharge(1), 3)

	// Unstable Core
	hooks.Register(core.Cinderling, core.AtTurnStart,
		abilities.SelfDamageGainCharge(5, 1), 1)

	// Final Spark
	hooks.Register(core.Pyronix, core.OnAnyDeath,
		abilities.AttackRandomMinicon(15, 1), uint(math.Inf(1)))

	// Message
	utils.Logger.Infoln("Hooks Registered Successfully")
}
