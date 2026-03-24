package dto

import "github.com/delta/arcadia-backend-v2/server/core"

// Event DTO
type EventDTO struct {
	State					*GameStateDTO			`json:"state,omitempty"`

	Caster				*PlayerDTO				`json:"caster,omitempty"`
	Defender			*PlayerDTO				`json:"defender,omitempty"`

	// Minicons
	Source				*CardDTO					`json:"source,omitempty"`
	Targets				[]*TargetDTO			`json:"targets"`

	HookManager		*HookManager			`json:"hookManager,omitempty"`	

	// If Choose Element Cards
	Element				*core.ElementName	`json:"element,omitempty"`
}

type Resolver func(*EventDTO) error
type PassiveResolver func(*EventDTO, *CardDTO) error
type Registry map[uint]Resolver
