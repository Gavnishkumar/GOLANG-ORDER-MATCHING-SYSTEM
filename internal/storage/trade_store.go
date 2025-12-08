package storage

import (
	"database/sql"
	"fmt"

	"github.com/GavnishCarousell/order-matching-system/internal/models"
)

type TradeStore struct {
	db *sql.DB
}

func NewTradeStore(db *sql.DB) *TradeStore {
	return &TradeStore{db: db}
}

func (s *TradeStore) CreateTrade(tx *sql.Tx, trade *models.Trade) error {
	query := `INSERT INTO trades (symbol, buy_order_id, sell_order_id, price, quantity) VALUES (?, ?, ?, ?, ?)`

	_, err := tx.Exec(query, trade.Symbol, trade.BuyOrderID, trade.SellOrderID, trade.Price, trade.Quantity)
	if err != nil {
		return fmt.Errorf("failed to create trade: %w", err)
	}
	return nil
}

func (s *TradeStore) GetTradesBySymbol(symbol string) ([]*models.Trade, error) {
	query := `SELECT id, symbol, buy_order_id, sell_order_id, price, quantity, executed_at FROM trades WHERE symbol = ? ORDER BY executed_at DESC LIMIT 50`
	rows, err := s.db.Query(query, symbol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trades []*models.Trade
	for rows.Next() {
		var trade models.Trade
		if err := rows.Scan(&trade.ID, &trade.Symbol, &trade.BuyOrderID, &trade.SellOrderID, &trade.Price, &trade.Quantity, &trade.ExecutedAt); err != nil {
			return nil, err
		}
		trades = append(trades, &trade)
	}
	return trades, nil
}
