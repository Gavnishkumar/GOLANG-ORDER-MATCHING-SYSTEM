package models

import (
	"time"
)

type Trade struct {
	ID          uint64    `json:"id"`
	Symbol      string    `json:"symbol"`
	BuyOrderID  uint64    `json:"buy_order_id"`
	SellOrderID uint64    `json:"sell_order_id"`
	Quantity    float64   `json:"quantity"`
	Price       float64   `json:"price"`
	ExecutedAt  time.Time `json:"executed_at"`
	MakerOrder  *Order    `json:"-"`
}
