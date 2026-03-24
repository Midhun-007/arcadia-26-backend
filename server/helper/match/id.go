package match

import "github.com/google/uuid"

func NextMatchID() string {
	return uuid.NewString()
}
