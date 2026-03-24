package actions

import (
	"github.com/delta/arcadia-backend-v2/server/dto"
)

// Apply an Effect
func AddEffect(minicon **dto.MiniconDTO, effect dto.EffectDTO, turns int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		effect.Turns = turns
		(*minicon).Effects = append((*minicon).Effects, effect.Clone())
		return nil
	}
}

// Extend an Effect
func ExtendEffect(effect **dto.EffectDTO, turns int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		(*effect).Turns += turns
		return nil
	}
}

// Extend All Effects
func ExtendAllEffects(minicon **dto.MiniconDTO, turns int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		for _, effect := range (*minicon).Effects {
			if err := ExtendEffect(&effect, turns)(ctx); err != nil {
				return err
			}
		}
		return nil
	}
}

// Remove an Effect
func RemoveEffect(minicon **dto.MiniconDTO, effect *dto.EffectDTO) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		FinalEffects := []*dto.EffectDTO{}
		for i := range (*minicon).Effects {
			if effect != (*minicon).Effects[i] {
				FinalEffects = append(FinalEffects, (*minicon).Effects[i])
			}
		}
		(*minicon).Effects = FinalEffects
		return nil
	}
}

// Remove All Effects
func RemoveAllEffect(minicon **dto.MiniconDTO) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		(*minicon).Effects = []*dto.EffectDTO{}
		return nil
	}
}
