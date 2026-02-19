package dto

import "errors"

var (
	ErrNotFound        = errors.New("product not found")
	ErrNotActive       = errors.New("product is not active")
	ErrAlreadyActive   = errors.New("product is already active")
	ErrAlreadyInactive = errors.New("product is already inactive")
	ErrNoDiscount      = errors.New("product has no discount")
	ErrInvalidDiscount = errors.New("discount end date must be after start date")
	ErrDiscountNotNow  = errors.New("discount is not valid at the current time")
)
