package dto

// User DTO
type UserDTO struct {
	ID            uint   `json:"id"`
	LastLogin     string `json:"lastLogin"`
	CurrentDeckID uint   `json:"currentDeckID"`

	Username     string `json:"username"`
	Trophies     uint   `json:"trophies"`
	XP           uint   `json:"xp"`
	Coins        uint   `json:"coins"`
	ReferralCode string `json:"referralCode"`

	Email        string    `json:"email"`
	Name         string    `json:"name"`
	FormFilled   bool      `json:"formFilled"`
	College      string    `json:"college"`
	Contact      string    `json:"contact"`
	Avatar       AvatarDTO `json:"avatar"`
	IsFirstLogin bool      `json:"isFirstLogin"`
}
