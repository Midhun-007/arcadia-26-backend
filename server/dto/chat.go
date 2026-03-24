package dto

type ChatMessageDTO struct {
	UserID    uint   `json:"user_id"`
	Sender    string `json:"sender"`
	Text      string `json:"text"`
	Timestamp int64  `json:"timestamp"`
}
