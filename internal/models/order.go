package models

import (
	"time"
)

type Side string
type Type string
type Status string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

const (
	TypeLimit  Type = "limit"
	TypeMarket Type = "market"
)

const (
	StatusOpen            Status = "open"
	StatusPartiallyFilled Status = "partially_filled"
	StatusFilled          Status = "filled"
	StatusCanceled        Status = "canceled"
)

type Order struct {
	ID                uint64    `json:"id"`
	Symbol            string    `json:"symbol"`
	Side              Side      `json:"side"`
	Type              Type      `json:"type"`
	Status            Status    `json:"status"`
	Price             float64   `json:"price,omitempty"` // omitempty for market orders
	Quantity          float64   `json:"quantity"`
	RemainingQuantity float64   `json:"remaining_quantity"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
