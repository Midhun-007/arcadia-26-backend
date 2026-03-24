package score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	. "github.com/delta/arcadia-backend-v2/server/score/attacks"
)

var AttackScoreRegistry = map[uint]func(state *dto.GameStateDTO,
	source *dto.CardDTO) (float64, []dto.ClientTargetDTO){
	3:  WindUpPunch(2, 20, 1),
	4:  TempestBreaker(4, 40, 20),
	6:  SwiftStrike(0, 12),
	7:  SuffocatingGust(2, 25, 2),
	8:  StormageBeckoning(0, 1),
	9:  CommandStormlets(3, 25, 10),
	10: CycloneFury(2, 12),
	11: RumblingSky(1, 10),

	12: StoneBind(1, 12, core.Bind, 1),
	13: GeodeShatter(3, 30, core.Shatter, 2, 1),
	14: RunesOfJudgement(1, core.Runes, 2),
	16: MagneticDraw(1, 10, 1),
	17: MagneticFlow(3, 20, 1, 1, 1),
	19: RubbleAid(2, 6, 1),
	20: RiseOfTheEarthborns(4),
	23: StoneSwipe(1, 15),
	24: CoreAwakening(3, 50),

	26: DisruptingPulse(1, core.Confuse, 1, 1),
	27: ThoughtTransfer(2, 1),
	29: ThoughtSpark(1, 1, 10),
	30: CognitiveSurge(4),

	32: PsionicLance(1, 10),
	33: HierophantSpell(4, 8),

	35: Singe(1, 12),
	36: EmberFlare(3, 25, 2),

	38: EmberScratch(1, 10, 18),
	39: BlazingTrail(3, 25, 15),
}

var CardScoreRegistry = map[uint]func(state *dto.GameStateDTO) (float64,
	[]dto.ClientTargetDTO){
	// Support Cards

	// Health
	29: HealMinicon(10, 1),
	30: HealMinicon(15, 1),
	41: HealMinicon(8, 2),
	43: ConditionalHeal(5, 25, 1),
	44: ElementalHeal(core.Gust, 15, 1),
	49: ElementalHeal(core.Geo, 15, 1),
	54: ElementalHeal(core.Psychic, 15, 1),
	58: ElementalHeal(core.Flame, 15, 1),

	// Charge
	32: ChargeMinicon(1, 1),
	39: RemoveCharge(1, 1),
	46: ElementalCharge(core.Gust, 2, 1),
	51: ElementalCharge(core.Geo, 2, 1),
	56: ElementalCharge(core.Psychic, 2, 1),
	60: ElementalCharge(core.Flame, 2, 1),

	// Shield
	31: ShieldMinicon(1, 1),
	35: ElementalResonance(1),
	45: ElementalShield(core.Gust, 2, 1),
	50: ElementalShield(core.Geo, 2, 1),
	55: ElementalShield(core.Psychic, 2, 1),
	59: ElementalShield(core.Flame, 2, 1),

	// Draw
	33: DrawCards(1),
	47: ElementalDraw(core.Gust, 2, 2),
	52: ElementalDraw(core.Geo, 2, 2),
	57: ElementalDraw(core.Psychic, 2, 2),
	61: ElementalDraw(core.Flame, 2, 2),

	// Effect
	36: RemoveAllEffects(1),
	37: GiveEffect(core.Shatter, 1, 1),
	38: GiveEffect(core.Confuse, 1, 2),
	40: RemoveRandomEffect(1),

	// Retreat
	34: QuickRetreat(1),

	// Summon
	48: CreateTokens(core.Stormlet, 1),
	53: CreateTokens(core.Rubblette, 1),

	// Strategy Cards
	14: CountermindGambit(0.5, 1, 1),
	16: PivotFormation(8),
	18: FalseInitiative(2),
	23: TurnSkipTether(4),
	28: ErosionRitual,
}

func GetCardScore(state *dto.GameStateDTO,
	id uint, isRecursive bool) (float64, []dto.ClientTargetDTO) {
	if isRecursive {
		score := baseScore[id]
		if score != 0 {
			return score, []dto.ClientTargetDTO{}
		}
	}
	ScoreResolver := CardScoreRegistry[id]
	if ScoreResolver == nil {
		player := state.GetCurrPlayer()
		for _, card := range player.Hand {
			if card != nil && card.ID == id && card.Type == core.MiniconCard {
				if player.GetBoardSize() >= int(player.MaxMiniconSlots) {
					return 0, []dto.ClientTargetDTO{}
				}
				return Score["Minicon"], []dto.ClientTargetDTO{}
			}
		}
		return 0, []dto.ClientTargetDTO{}
	}
	return ScoreResolver(state)
}
func GetAtkScore(state *dto.GameStateDTO,
	source *dto.CardDTO, id uint) (float64, []dto.ClientTargetDTO) {
	ScoreResolver := AttackScoreRegistry[id]
	if ScoreResolver == nil {
		return 0, []dto.ClientTargetDTO{}
	}
	return ScoreResolver(state, source)
}

func InitScoreRegistry() {
	CardScoreRegistry[13] = TacticalDraw
	CardScoreRegistry[17] = ReconstructSequence(2, 3)
	CardScoreRegistry[21] = DumpsterDiving
	CardScoreRegistry[25] = GamblersSequence(3, 1)
	CardScoreRegistry[26] = AstrologicalDrift
}
