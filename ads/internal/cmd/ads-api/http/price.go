package http

import (
	"errors"
	"math"
)

// maxPriceCents is the largest amount a float64 represents without losing cents.
const maxPriceCents = 1 << 53

var (
	errPriceOutOfRange = errors.New("price is out of range")
	errPriceMismatch   = errors.New("price and price_cents do not match")
)

// centsToPrice converts an amount in cents to the decimal amount exposed by the API.
func centsToPrice(cents int64) float64 {
	return float64(cents) / 100
}

// priceToCents converts a decimal amount to cents. It rounds because 19.99 * 100 is 1998.9999999999998 in floating point.
func priceToCents(price float64) (int64, error) {
	cents := math.Round(price * 100)
	if math.Abs(cents) > maxPriceCents {
		return 0, errPriceOutOfRange
	}

	return int64(cents), nil
}
