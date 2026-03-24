package dto

import "github.com/delta/arcadia-backend-v2/server/core"

// ClientTargetDTO
type ClientTargetDTO struct {
	ID		uint							`json:"id"`
	Type	core.TargetType		`json:"type"`
}

// ClientActionDTO
type ClientActionDTO struct {
	Type 				core.ActionType 		`json:"type"`

	EntityID    uint								`json:"entityID,omitempty"`
	ResolverID	uint								`json:"resolverID,omitempty"`
	TargetSlots []ClientTargetDTO		`json:"targetSlots,omitempty"`
	Element     *core.ElementName		`json:"element,omitempty"`
}