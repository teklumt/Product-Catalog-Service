package services

import (
	"math/big"
	"product-catalog-service/internal/app/product/domain"
	"time"
)

type PricingCalculator struct{}

func NewPricingCalculator() *PricingCalculator {
	return &PricingCalculator{}
}

func (pc *PricingCalculator) CalculateEffectivePrice(basePrice *domain.Money, discount *domain.Discount, now time.Time) *domain.Money {
	if discount == nil || !discount.IsValidAt(now) {
		return basePrice
	}

	basePriceRat := basePrice.Rat()
	discountPercent := discount.PercentageRat()

	// Calculate discount amount: basePrice * (discountPercent / 100)
	discountAmount := new(big.Rat).Mul(basePriceRat, discountPercent)
	discountAmount = discountAmount.Quo(discountAmount, big.NewRat(100, 1))

	// Calculate final price: basePrice - discountAmount
	finalPrice := new(big.Rat).Sub(basePriceRat, discountAmount)

	return domain.NewMoneyFromRat(finalPrice)
}
