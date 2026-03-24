package actions

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/dto"
)

// Add a Job with <resolver> Resolver and <turns> Turns
func AddJob(resolver dto.Resolver, turns uint) dto.Resolver {
	return func (ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}
		ctx.Caster.Dispatcher = append(ctx.Caster.Dispatcher, &dto.JobDTO{
			Resolver: resolver,
			Turns: turns,
		})
		return nil
	}
}
