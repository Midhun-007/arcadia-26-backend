package dto

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/model"
)

// Card DTO
type CardDTO struct {
	ID						uint					`json:"id"`
	EntityID			uint					`json:"entityID"`
	Name					string				`json:"name"`
	Rarity				core.Rarity		`json:"rarity"`
	Type					core.CardType	`json:"type"`
	Description		string				`json:"description"`
	ImageLink			string				`json:"imageLink"`

	Minicon				*MiniconDTO		`json:"minicon,omitempty"`
}

// Target DTO
type TargetDTO struct {
	Card		*CardDTO				`json:"card"`
	Type		core.TargetType	`json:"type"`
}

// Model -> DTO
type DeckCardDTO struct {
	CardID   uint    `json:"cardId"`
	Quantity uint    `json:"quantity"`
	Card     CardDTO `json:"card"`
}

type OwnedCardDTO struct {
	Quantity	uint	`json:"quantity"`
	PlayerID	uint	`json:"playerID"`
	CardID		uint	`json:"cardID"`
}

type CardRewardDTO struct {
	CardID   uint `json:"cardID"`
	Quantity uint `json:"quantity"`
}

func ToCardDTO(card model.Card, minicon *MiniconDTO) CardDTO {
	return CardDTO{
		ID:						card.ID,
		EntityID: 		0,
		Name:					card.Name,
		Description:	card.Description,
		Rarity: 			card.Rarity,
		Type: 				card.Type,
		ImageLink: 		card.ImageLink,
		Minicon: 			minicon,		
	}
}

func ToOwnedCardDTO(card model.OwnedCard) OwnedCardDTO {
	return OwnedCardDTO{
		CardID: card.ID,
		PlayerID: card.PlayerID,
		Quantity: card.Quantity,
	}
}

// Card Methods

// Clone
func (card CardDTO) Clone() CardDTO {
	clone := card
	clone.Minicon = card.Minicon.Clone()

	return clone
}

func MultiClone(cards []*CardDTO) []*CardDTO {
	clone := make([]*CardDTO, len(cards))
	for i, card := range cards {
		if card != nil {
			c := card.Clone()
			clone[i] = &c
		}
	}
	return clone
}

// Filter Targets
func FilterTargets(ctx *EventDTO, targetType core.TargetType) ([]*CardDTO, error) {
	caster := ctx.Caster
	defender := ctx.Defender

	if caster == nil || defender == nil {
		return nil, errors.New("missing player")
	}

	cards := []*CardDTO{}
	for _, target := range ctx.Targets {
		if target.Type == targetType {
			cards = append(cards, target.Card)
		}
	}
	return cards, nil
}
