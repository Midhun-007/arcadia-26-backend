package dto

type MarketCardDTO struct {
	CardDTO
	Price uint `json:"price"`
	AvailableQuantity uint `json:"availableQuantity"`
}

type PurchaseCardRequest struct {
	CardID uint `json:"cardId" binding:"required"`
	Quantity uint `json:"quantity" binding:"required,min=1"`
}
type MarketResponse map[string][]MarketCardDTO