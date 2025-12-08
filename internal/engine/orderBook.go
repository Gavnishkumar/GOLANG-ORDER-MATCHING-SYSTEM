package engine

import (
	"sort"
	"sync"

	"github.com/GavnishCarousell/order-matching-system/internal/models"
)

type OrderBook struct {
	Bids []*models.Order
	Asks []*models.Order
	mu   sync.RWMutex
}

func NewOrderBook() *OrderBook {
	return &OrderBook{
		Bids: make([]*models.Order, 0),
		Asks: make([]*models.Order, 0),
	}
}

func (ob *OrderBook) AddBuyOrder(order *models.Order) {
	ob.Bids = append(ob.Bids, order)
	sort.Slice(ob.Bids, func(i, j int) bool {
		if ob.Bids[i].Price == ob.Bids[j].Price {
			return ob.Bids[i].ID < ob.Bids[j].ID
		}
		return ob.Bids[i].Price > ob.Bids[j].Price
	})
}

func (ob *OrderBook) AddSellOrder(order *models.Order) {
	ob.Asks = append(ob.Asks, order)
	sort.Slice(ob.Asks, func(i, j int) bool {
		if ob.Asks[i].Price == ob.Asks[j].Price {
			return ob.Asks[i].ID < ob.Asks[j].ID
		}
		return ob.Asks[i].Price < ob.Asks[j].Price
	})
}
