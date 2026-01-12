package models

import "time"

type Order struct {
	ID         int       `json:"id"`
	Customer   string    `json:"customer"`
	TotalPrice float64   `json:"total_price"`
	CreatedAt  time.Time `json:"created_at"`
}
