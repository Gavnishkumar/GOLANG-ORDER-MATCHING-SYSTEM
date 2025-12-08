package engine

import (
	"database/sql"
	"fmt"
	"log"
	"sort"
	"sync"

	"github.com/GavnishCarousell/order-matching-system/internal/models"
	"github.com/GavnishCarousell/order-matching-system/internal/storage"
)

type MatchingEngine struct {
	OrderBooks map[string]*OrderBook
	db         *sql.DB
	orderStore *storage.OrderStore
	tradeStore *storage.TradeStore
	mu         sync.Mutex
}

type PriceLevel struct {
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
}

func NewMatchingEngine(db *sql.DB, os *storage.OrderStore, ts *storage.TradeStore) *MatchingEngine {
	return &MatchingEngine{
		OrderBooks: make(map[string]*OrderBook),
		db:         db,
		orderStore: os,
		tradeStore: ts,
	}
}

func (me *MatchingEngine) LoadOrders() error {
	log.Println("Loading open orders from database...")
	orders, err := me.orderStore.GetOpenOrders()
	if err != nil {
		return err
	}

	for _, order := range orders {
		if order.Type == "market" {
			continue
		}
		book, ok := me.OrderBooks[order.Symbol]
		if !ok {
			book = NewOrderBook()
			me.OrderBooks[order.Symbol] = book
		}
		if order.Side == models.SideBuy {
			book.AddBuyOrder(order)
		} else {
			book.AddSellOrder(order)
		}
	}
	log.Printf("Loaded %d open orders into the engine.", len(orders))
	return nil
}

func (me *MatchingEngine) ProcessOrder(order *models.Order) ([]*models.Trade, error) {
	me.mu.Lock()
	book, ok := me.OrderBooks[order.Symbol]
	if !ok {
		book = NewOrderBook()
		me.OrderBooks[order.Symbol] = book
	}
	me.mu.Unlock()

	book.mu.Lock()
	defer book.mu.Unlock()

	var trades []*models.Trade
	if order.Side == models.SideBuy {
		trades = me.matchBuyOrder(order, book)
	} else {
		trades = me.matchSellOrder(order, book)
	}
	log.Printf("Matched %d trades for order %d ganvish %d", len(trades), order.ID, order.Status)
	if len(trades) >= 0 {
		tx, err := me.db.Begin()
		if err != nil {
			return nil, err
		}
		defer func() {
			if p := recover(); p != nil {
				tx.Rollback()
				panic(p)
			} else if err != nil {
				tx.Rollback()
			} else {
				err = tx.Commit()
			}
		}()

		for _, trade := range trades {
			log.Printf("Persisting trade %d for order %d", trade.ID, trade.MakerOrder.ID)
			if err = me.tradeStore.CreateTrade(tx, trade); err != nil {
				return nil, err
			}
			if err = me.orderStore.UpdateOrderState(tx, trade.MakerOrder); err != nil {
				return nil, err
			}
		}
		log.Printf("check order state %d", order.Status)
		if err = me.orderStore.UpdateOrderState(tx, order); err != nil {
			return nil, err
		}
		return trades, err
	}

	return nil, nil
}

func (me *MatchingEngine) matchBuyOrder(takerOrder *models.Order, book *OrderBook) []*models.Trade {
	log.Printf("Matching BUY order %d: %f @ %f", takerOrder.ID, takerOrder.Quantity, takerOrder.Price)
	trades := make([]*models.Trade, 0)

	for i := 0; i < len(book.Asks); {
		makerOrder := book.Asks[i]

		canMatch := takerOrder.Type == models.TypeMarket || takerOrder.Price >= makerOrder.Price
		if !canMatch {
			break
		}

		tradeQuantity := min(takerOrder.RemainingQuantity, makerOrder.RemainingQuantity)
		tradePrice := makerOrder.Price

		log.Printf("MATCH: Buy Order %d matched with Sell Order %d for quantity %f @ price %f",
			takerOrder.ID, makerOrder.ID, tradeQuantity, tradePrice)

		trade := &models.Trade{
			Symbol:      takerOrder.Symbol,
			BuyOrderID:  takerOrder.ID,
			SellOrderID: makerOrder.ID,
			Quantity:    tradeQuantity,
			Price:       tradePrice,
			MakerOrder:  makerOrder,
		}
		trades = append(trades, trade)

		takerOrder.RemainingQuantity -= tradeQuantity
		makerOrder.RemainingQuantity -= tradeQuantity

		if takerOrder.RemainingQuantity == 0 {
			takerOrder.Status = models.StatusFilled
		} else {
			takerOrder.Status = models.StatusPartiallyFilled
		}

		if makerOrder.RemainingQuantity == 0 {
			makerOrder.Status = models.StatusFilled
			book.Asks = append(book.Asks[:i], book.Asks[i+1:]...)
		} else {
			makerOrder.Status = models.StatusPartiallyFilled
			i++
		}

		if takerOrder.RemainingQuantity == 0 {
			break
		}
	}

	if takerOrder.Type == models.TypeLimit && takerOrder.RemainingQuantity > 0 {
		book.AddBuyOrder(takerOrder)
	}
	if takerOrder.Type == models.TypeMarket && takerOrder.RemainingQuantity > 0 {
		takerOrder.Status = models.StatusCanceled
		log.Printf("Unfilled portion of market buy order %d (%f) is canceled.", takerOrder.ID, takerOrder.RemainingQuantity)
	}
	return trades
}

func (me *MatchingEngine) matchSellOrder(takerOrder *models.Order, book *OrderBook) []*models.Trade {
	log.Printf("Matching SELL order %d: %f @ %f", takerOrder.ID, takerOrder.Quantity, takerOrder.Price)
	trades := make([]*models.Trade, 0)

	for i := 0; i < len(book.Bids); {
		makerOrder := book.Bids[i]

		canMatch := takerOrder.Type == models.TypeMarket || takerOrder.Price <= makerOrder.Price
		if !canMatch {
			break
		}

		tradeQuantity := min(takerOrder.RemainingQuantity, makerOrder.RemainingQuantity)
		tradePrice := makerOrder.Price

		log.Printf("MATCH: Sell Order %d matched with Buy Order %d for quantity %f @ price %f",
			takerOrder.ID, makerOrder.ID, tradeQuantity, tradePrice)

		trade := &models.Trade{
			Symbol:      takerOrder.Symbol,
			BuyOrderID:  makerOrder.ID,
			SellOrderID: takerOrder.ID,
			Quantity:    tradeQuantity,
			Price:       tradePrice,
			MakerOrder:  makerOrder,
		}
		trades = append(trades, trade)

		takerOrder.RemainingQuantity -= tradeQuantity
		makerOrder.RemainingQuantity -= tradeQuantity

		if takerOrder.RemainingQuantity == 0 {
			takerOrder.Status = models.StatusFilled
		} else {
			takerOrder.Status = models.StatusPartiallyFilled
		}

		if makerOrder.RemainingQuantity == 0 {
			makerOrder.Status = models.StatusFilled
			book.Bids = append(book.Bids[:i], book.Bids[i+1:]...)
		} else {
			makerOrder.Status = models.StatusPartiallyFilled
			i++
		}

		if takerOrder.RemainingQuantity == 0 {
			break
		}
	}

	if takerOrder.Type == models.TypeLimit && takerOrder.RemainingQuantity > 0 {
		book.AddSellOrder(takerOrder)
	}
	if takerOrder.Type == models.TypeMarket && takerOrder.RemainingQuantity > 0 {
		takerOrder.Status = models.StatusCanceled
		log.Printf("Unfilled portion of market sell order %d (%f) is canceled.", takerOrder.ID, takerOrder.RemainingQuantity)
	}
	return trades
}

func (me *MatchingEngine) CancelOrder(orderID uint64, side models.Side, symbol string) error {
	book, ok := me.OrderBooks[symbol]
	if !ok {
		return fmt.Errorf("order book for symbol %s not found", symbol)
	}

	book.mu.Lock()
	defer book.mu.Unlock()

	var orders *[]*models.Order
	if side == models.SideBuy {
		orders = &book.Bids
	} else {
		orders = &book.Asks
	}

	for i, order := range *orders {
		if order.ID == orderID {
			*orders = append((*orders)[:i], (*orders)[i+1:]...)

			return me.orderStore.CancelOrder(orderID)
		}
	}

	return fmt.Errorf("order %d not found in the live order book", orderID)
}

func (me *MatchingEngine) GetOrderBookSnapshot(symbol string) (bids []PriceLevel, asks []PriceLevel) {
	book, ok := me.OrderBooks[symbol]
	if !ok {
		return []PriceLevel{}, []PriceLevel{}
	}

	book.mu.RLock()
	defer book.mu.RUnlock()

	bidLevels := make(map[float64]float64)
	for _, bid := range book.Bids {
		bidLevels[bid.Price] += bid.RemainingQuantity
	}
	for price, quantity := range bidLevels {
		bids = append(bids, PriceLevel{Price: price, Quantity: quantity})
	}
	sort.Slice(bids, func(i, j int) bool { return bids[i].Price > bids[j].Price })

	askLevels := make(map[float64]float64)
	for _, ask := range book.Asks {
		askLevels[ask.Price] += ask.RemainingQuantity
	}
	for price, quantity := range askLevels {
		asks = append(asks, PriceLevel{Price: price, Quantity: quantity})
	}
	sort.Slice(asks, func(i, j int) bool { return asks[i].Price < asks[j].Price })

	return bids, asks
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
