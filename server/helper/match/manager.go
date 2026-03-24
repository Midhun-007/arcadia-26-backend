package match

import "github.com/delta/arcadia-backend-v2/server/dto"

func NewMatchManager() *dto.MatchManager {
	return &dto.MatchManager{
		Matches: make(map[string]*dto.Match),
	}
}


var Manager = NewMatchManager()