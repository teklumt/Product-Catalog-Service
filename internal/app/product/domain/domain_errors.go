package domain

import "errors"

var (
	ErrProductNotFound         = errors.New("product not found")
	ErrProductNotActive        = errors.New("product not active")
	ErrInvalidDiscountPercent  = errors.New("invalid discount percentage")
	ErrInvalidDiscountPeriod   = errors.New("invalid discount period")
	ErrProductAlreadyActive    = errors.New("product already active")
	ErrProductAlreadyInactive  = errors.New("product already inactive")
	ErrInvalidProductName      = errors.New("invalid product name")
	ErrInvalidCategory         = errors.New("invalid category")
	ErrInvalidPrice            = errors.New("invalid price")
)
