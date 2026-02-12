package domain

import (
	"math/big"
	"time"
)

type Discount struct {
	percentage *big.Rat
	startDate  time.Time
	endDate    time.Time
}

func NewDiscount(percentStr string, startDate, endDate time.Time) (*Discount, error) {
	percent := new(big.Rat)
	if _, ok := percent.SetString(percentStr); !ok {
		return nil, ErrInvalidDiscountPercent
	}

	if percent.Cmp(big.NewRat(0, 1)) < 0 || percent.Cmp(big.NewRat(100, 1)) > 0 {
		return nil, ErrInvalidDiscountPercent
	}

	if endDate.Before(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}

	return &Discount{
		percentage: percent,
		startDate:  startDate,
		endDate:    endDate,
	}, nil
}

func (d *Discount) Percentage() string {
	return d.percentage.FloatString(2)
}

func (d *Discount) PercentageRat() *big.Rat {
	return new(big.Rat).Set(d.percentage)
}

func (d *Discount) StartDate() time.Time {
	return d.startDate
}

func (d *Discount) EndDate() time.Time {
	return d.endDate
}

func (d *Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.startDate) && !t.After(d.endDate)
}
