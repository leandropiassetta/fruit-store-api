package domain

import (
	"errors"
	"time"
)

type Fruit struct {
	ID              string
	Name            string
	Price           float64
	QuantityInStock int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (f *Fruit) Validate() error {
	if f.Name == "" {
		return errors.New("fruit name is required")
	}

	if f.Price <= 0 {
		return errors.New("fruit price must be greater than 0")
	}

	if f.QuantityInStock < 0 {
		return errors.New("fruit quantity cannot be negative")
	}

	return nil
}
