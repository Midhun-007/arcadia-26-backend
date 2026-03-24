package actions

import (
	"errors"
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/hooks"
)

// Check Sufficient Charge
func HasSufficientCharge(minicon **dto.MiniconDTO, charge int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if minicon == nil || (*minicon) == nil {
			return errors.New("missing minicon")
		}

		if (*minicon).Charge < uint(charge) {
			return errors.New("insufficient charge")
		}
		return nil
	}
}

// Check Element
func ValidateElement(minicon **dto.MiniconDTO, element core.ElementName) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if minicon == nil || (*minicon) == nil {
			return errors.New("missing minicon")
		}

		if (*minicon).Element.Name != element {
			return errors.New("element mismatch")
		}
		return nil
	}
}

// Get or Lose Charge
func ModifyCharge(minicon **dto.MiniconDTO, delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if minicon == nil || (*minicon) == nil {
			return errors.New("modify charge : missing minicon")
		}

		// Performing Maths in Int Space
		charge := int((*minicon).Charge)
		charge += delta

		if charge < 0 {
			(*minicon).Charge = 0
		} else {
			(*minicon).Charge = uint(charge)
		}
		return nil
	}
}

// Restore Health or Damage Taken
func ModifyHealth(minicon **dto.MiniconDTO, delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if minicon == nil || (*minicon) == nil {
			return errors.New("modify health : missing minicon")
		}

		// Performing Maths in Int Space
		health := int((*minicon).Health)

		// If Damage Taken and Minicon has a Shield
		if delta < 0 && (*minicon).Shield > 0 {
			block := core.ShieldBlockDamage // Constant

			blockDamage := int((*minicon).Shield) * block
			damage := -delta

			if blockDamage < damage {
				health -= (damage - blockDamage)
				(*minicon).Shield = 0
			} else {
				(*minicon).Shield -= uint((damage + block - 1) / block)
			}
		} else {
			health += delta
		}

		if health <= 0 {
			(*minicon).Health = 0
			if err := MiniconDeath(minicon)(ctx); err != nil {
				return err
			}
		} else if health > int((*minicon).MaxHealth) {
			(*minicon).Health = (*minicon).MaxHealth
		} else {
			(*minicon).Health = uint(health)
		}

		return nil
	}
}

// Attack Minicon
func AttackMinicon(source *dto.CardDTO,
	target **dto.MiniconDTO, delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if source == nil {
			return errors.New("missing source minicon")
		}

		currentDamage := float64(delta) + float64(ctx.Caster.Metadata.BonusAttack)
		for _, effect := range source.Minicon.Effects {
			switch effect.Name {
			case core.Confuse:
				chance := rand.Intn(100)
				if chance < int(core.ConfusePercent*100) {
					if ctx.Caster == nil {
						return errors.New("missing defender")
					}
					availableMinicons := []*dto.CardDTO{}
					for _, card := range ctx.Caster.Board {
						if card != nil && card.Minicon != nil {
							availableMinicons = append(availableMinicons, card)
						}
					}

					if len(availableMinicons) == 0 {
						return errors.New("no minicons on board")
					}

					targetIndex := rand.Intn(len(availableMinicons))
					*target = availableMinicons[targetIndex].Minicon

					currentDamage *= core.ShatterPercent
				}
			case core.Shatter:
				currentDamage *= core.ShatterPercent
			}
		}

		if err := ModifyHealth(target, -int(currentDamage))(ctx); err != nil {
			return err
		}
		return nil
	}
}

// Death of a Minicon
func MiniconDeath(minicon **dto.MiniconDTO) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if minicon == nil || (*minicon) == nil {
			return errors.New("cannot find minicon")
		}

		for i := range ctx.Caster.Board {
			card := ctx.Caster.Board[i]
			if card != nil && card.Minicon == (*minicon) {
				hooks.UnSubscribe(ctx, card.EntityID)
				ctx.Caster.Discard = append(ctx.Caster.Discard, card)
				ctx.Caster.Board[i] = nil
				ctx.Defender.Metadata.Prizes++
			}
		}

		for i := range ctx.Defender.Board {
			card := ctx.Defender.Board[i]
			if card != nil && card.Minicon == (*minicon) {
				hooks.UnSubscribe(ctx, card.EntityID)
				ctx.Defender.Discard = append(ctx.Defender.Discard, card)
				ctx.Defender.Board[i] = nil
				ctx.Caster.Metadata.Prizes++
			}
		}

		CheckEndGame(ctx)
		return hooks.Trigger(ctx, core.OnAnyDeath, 1)
	}
}

// Give Shield or Remove Shield
func ModifyShield(minicon **dto.MiniconDTO, delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if minicon == nil || (*minicon) == nil {
			return errors.New("modify shield : missing minicon")
		}

		shield := int((*minicon).Shield)
		shield += delta

		if shield < 0 {
			(*minicon).Shield = 0
		} else if shield > 3 {
			(*minicon).Shield = 3
		} else {
			(*minicon).Shield = uint(shield)
		}

		return nil
	}
}
