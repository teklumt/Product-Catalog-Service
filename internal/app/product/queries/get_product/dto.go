package get_product

import "time"

type ProductDTO struct {
	ProductID      string
	Name           string
	Description    string
	Category       string
	BasePrice      string
	EffectivePrice string
	Status         string
	Discount       *DiscountDTO
}

type DiscountDTO struct {
	Percent   string
	StartDate time.Time
	EndDate   time.Time
}
