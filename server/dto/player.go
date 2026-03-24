package dto

import (
	"errors"
)

// Metadata DTO
type MetadataDTO struct {
	Events					uint	`json:"events"`

	IsAttack				bool	`json:"isAttack"`
	IsStrategy			bool	`json:"isStrategy"`
	Attacks					int		`json:"attacks"`
	BonusAttack			int		`json:"bonusAttack"`
	
	Prizes					uint	`json:"prizes"`
}

// Player DTO
type PlayerDTO struct {
	ID            	uint      			`json:"id"`
	Name          	string    			`json:"name"`
	Trophies      	uint       			`json:"trophies"`
	Avatar        	AvatarDTO 			`json:"avatar"`
	CurrentDeckID 	uint      			`json:"currentDeckID"`

	NextEntityID		uint						`json:"nextEntityID"`
	MaxHandSize 		uint          	`json:"maxHandSize"`
	MaxMiniconSlots uint           	`json:"maxMiniconSlots"`
	
	Board       		[]*CardDTO 			`json:"board"`
	Hand        		[]*CardDTO 			`json:"hand"`

	Deck    				[]*CardDTO			`json:"deck"`
	Discard 				[]*CardDTO 			`json:"discard"`

	Metadata				MetadataDTO			`json:"metadata"`		
	Dispatcher			[]*JobDTO				`json:"dispatcher"`
}

// FrontEnd Player DTO
type FrontPlayerDTO struct {
	ID            	uint      			`json:"id"`
	Name          	string    			`json:"name"`
	Trophies      	uint       			`json:"trophies"`
	Avatar        	AvatarDTO 			`json:"avatar"`

	NextEntityID    uint `json:"nextEntityID"`
	MaxHandSize     uint `json:"maxHandSize"`
	MaxMiniconSlots uint `json:"maxMiniconSlots"`

	Board 			[]*CardDTO 				`json:"board"`
	Hand  			[]*CardDTO 				`json:"hand"`

	Deck    		int 							`json:"deck"`
	Discard 		[]*CardDTO 				`json:"discard"`

	Metadata		MetadataDTO				`json:"metadata"`
}

// Player Methods

// Find Minicon by Name
func (player *PlayerDTO) FindMinicons(name string) ([]*MiniconDTO, error) {
	if player == nil {
		return nil, errors.New("missing player")
	}
	minicons := []*MiniconDTO{}
	for _, card := range player.Board {
		if card == nil {
			continue
		} else if card.Minicon == nil {
			return nil, errors.New("non minicon card in slot")
		}
		if card.Name == name {
			minicons = append(minicons, card.Minicon)
		}
	}
	return minicons, nil
}

func (player *PlayerDTO) CloneFront() *FrontPlayerDTO {
	if player == nil {
		return nil
	}

	return &FrontPlayerDTO{
			ID:              player.ID,
			Name:            player.Name,
			Trophies:        player.Trophies,
			Avatar:          player.Avatar,

			Deck:            len(player.Deck),
			NextEntityID:    player.NextEntityID,
			
			Metadata:        player.Metadata,
			MaxHandSize:     player.MaxHandSize,
			MaxMiniconSlots: player.MaxMiniconSlots,

			Board:           MultiClone(player.Board),
			Hand:            MultiClone(player.Hand),
			Discard:         MultiClone(player.Discard),
	}
}

func (player *PlayerDTO) Clone() *PlayerDTO {
	if player == nil {
		return nil
	}

	return &PlayerDTO{
		ID:              player.ID,
		Name:            player.Name,
		Trophies:        player.Trophies,
		Avatar:          player.Avatar,
		CurrentDeckID: 	 player.CurrentDeckID,

		Deck:            MultiClone(player.Deck),
		NextEntityID:    player.NextEntityID,

		Metadata:        player.Metadata,
		MaxHandSize:     player.MaxHandSize,
		MaxMiniconSlots: player.MaxMiniconSlots,

		Board:           MultiClone(player.Board),
		Hand:            MultiClone(player.Hand),
		Discard:         MultiClone(player.Discard),
	}
}

func (player *PlayerDTO) ValidateBoard(entityID uint) bool {
	for _, card := range player.Board {
		if card == nil || card.Minicon == nil {
			continue
		}
		
		if card.EntityID == entityID {
			return true
		}
	}
	return false
}

func (player *PlayerDTO) GetCard(entityID uint) *CardDTO {
	for _, card := range player.Hand {
		if card == nil {
			continue
		}
		
		if card.EntityID == entityID {
			return card
		}
	}
	return nil
}


// Dispatch Jobs
func (player *PlayerDTO) DispatchJobs(ctx *EventDTO) error {
	if player == nil {
		return errors.New("missing player")
	}

	finalDispatcher := []*JobDTO{}
	for _, job := range player.Dispatcher {
		job.Turns--
		if job.Turns == 0 {
			if err := job.DispatchJob(ctx); err != nil {
				return err
			}
		} else {
			finalDispatcher = append(finalDispatcher, job)
		}
	}
	player.Dispatcher = finalDispatcher
	return nil
}

// Reset Metadata
func (player *PlayerDTO) ResetMetadata() {
	player.Metadata = MetadataDTO{
		Events: 0,
		IsAttack: true,
		IsStrategy: false,
		Attacks: 1,
		BonusAttack: 0,
	}
}

func (player *PlayerDTO) GetBoardSize() int{
	cnt := 0
	for _, card := range player.Board {
		if card == nil {
			continue
		}
		cnt++
	}
	return cnt
}
