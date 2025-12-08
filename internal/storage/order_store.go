package storage

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/GavnishCarousell/order-matching-system/internal/models"
)

type OrderStore struct {
	db *sql.DB
}

func NewOrderStore(db *sql.DB) *OrderStore {
	return &OrderStore{db: db}
}

func (s *OrderStore) CreateOrder(order *models.Order) (uint64, error) {
	var price sql.NullFloat64
	if order.Type == models.TypeLimit {
		price = sql.NullFloat64{Float64: order.Price, Valid: true}
	}

	query := `INSERT INTO orders 
		(symbol, side, type, status, price, quantity, remaining_quantity) 
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	res, err := s.db.Exec(query,
		order.Symbol,
		order.Side,
		order.Type,
		models.StatusOpen,
		price,
		order.Quantity,
		order.Quantity,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create order: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert ID: %w", err)
	}

	return uint64(id), nil
}

func (s *OrderStore) UpdateOrderState(tx *sql.Tx, order *models.Order) error {
	query := `UPDATE orders SET status = ?, remaining_quantity = ? WHERE id = ?`
	log.Printf("Updating order state for order %d", order.Status)
	_, err := tx.Exec(query, order.Status, order.RemainingQuantity, order.ID)
	if err != nil {
		return fmt.Errorf("failed to update order state for order %d: %w", order.ID, err)
	}
	return nil
}

func (s *OrderStore) GetOpenOrders() ([]*models.Order, error) {
	query := `SELECT id, symbol, side, type, status, price, quantity, remaining_quantity, created_at, updated_at FROM orders WHERE status IN (?, ?)`

	rows, err := s.db.Query(query, models.StatusOpen, models.StatusPartiallyFilled)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var order models.Order
		var price sql.NullFloat64
		if err := rows.Scan(&order.ID, &order.Symbol, &order.Side, &order.Type, &order.Status, &price, &order.Quantity, &order.RemainingQuantity, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		if price.Valid {
			order.Price = price.Float64
		}
		orders = append(orders, &order)
	}
	return orders, nil
}

func (s *OrderStore) CancelOrder(orderID uint64) error {
	query := `UPDATE orders SET status = ? WHERE id = ? AND status IN (?, ?)`

	res, err := s.db.Exec(query, models.StatusCanceled, orderID, models.StatusOpen, models.StatusPartiallyFilled)
	if err != nil {
		return fmt.Errorf("failed to cancel order %d: %w", orderID, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("order %d not found or not in a cancelable state", orderID)
	}

	return nil
}

func (s *OrderStore) GetOrderByID(id uint64) (*models.Order, error) {
	query := `SELECT id, symbol, side, type, status, price, quantity, remaining_quantity, created_at, updated_at FROM orders WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var order models.Order
	var price sql.NullFloat64
	err := row.Scan(&order.ID, &order.Symbol, &order.Side, &order.Type, &order.Status, &price, &order.Quantity, &order.RemainingQuantity, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order with ID %d not found", id)
		}
		return nil, err
	}
	if price.Valid {
		order.Price = price.Float64
	}
	return &order, nil
}
