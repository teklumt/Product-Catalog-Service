package domain

import "math/big"

type Money struct {
	rat *big.Rat
}

func NewMoney(numerator, denominator int64) *Money {
	return &Money{
		rat: big.NewRat(numerator, denominator),
	}
}

func NewMoneyFromRat(rat *big.Rat) *Money {
	return &Money{rat: new(big.Rat).Set(rat)}
}

func (m *Money) Numerator() int64 {
	return m.rat.Num().Int64()
}

func (m *Money) Denominator() int64 {
	return m.rat.Denom().Int64()
}

func (m *Money) String() string {
	f, _ := m.rat.Float64()
	return big.NewFloat(f).Text('f', 2)
}

func (m *Money) Rat() *big.Rat {
	return new(big.Rat).Set(m.rat)
}
