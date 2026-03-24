package match

import "sync"

var matchStartOnce sync.Map // map[string]*sync.Once

func getMatchOnce(matchID string) *sync.Once {
	once, _ := matchStartOnce.LoadOrStore(matchID, &sync.Once{})
	return once.(*sync.Once)
}

// func clearMatchOnce(matchID string) {
// 	matchStartOnce.Delete(matchID)
// }
