package api

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/GavnishCarousell/order-matching-system/internal/models"
)

type CreateOrderRequest struct {
	Symbol   string  `json:"symbol" binding:"required"`
	Side     string  `json:"side" binding:"required"`
	Type     string  `json:"type" binding:"required"`
	Quantity string  `json:"quantity" binding:"required"`
	Price    *string `json:"price"`
}

func (s *Server) handlePlaceOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quantity, _ := strconv.ParseFloat(req.Quantity, 64)

	order := &models.Order{
		Symbol:            req.Symbol,
		Side:              models.Side(req.Side),
		Type:              models.Type(req.Type),
		Quantity:          quantity,
		RemainingQuantity: quantity,
	}

	if req.Type == "limit" {
		if req.Price == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "price is required for limit orders"})
			return
		}
		price, _ := strconv.ParseFloat(*req.Price, 64)
		order.Price = price
	}

	orderID, err := s.orderStore.CreateOrder(order)
	if err != nil {
		log.Printf("Error creating order: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	order.ID = orderID
	log.Printf("Successfully created order with ID: %d", orderID)
	s.engine.ProcessOrder(order)

	c.JSON(http.StatusCreated, gin.H{
		"status":   "success",
		"message":  "Order placed successfully",
		"order_id": orderID,
	})
}

func (s *Server) handleCancelOrder(c *gin.Context) {
	orderIDStr := c.Param("orderId")
	orderID, err := strconv.ParseUint(orderIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	order, err := s.orderStore.GetOrderByID(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	if order.Status == models.StatusFilled || order.Status == models.StatusCanceled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot cancel an order that is already filled or canceled"})
		return
	}

	err = s.engine.CancelOrder(orderID, order.Side, order.Symbol)
	if err != nil {
		log.Printf("Failed to cancel order %d: %v", orderID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process cancellation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Order canceled successfully"})
}

func (s *Server) handleGetOrderBook(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol query parameter is required"})
		return
	}

	bids, asks := s.engine.GetOrderBookSnapshot(symbol)

	c.JSON(http.StatusOK, gin.H{
		"symbol": symbol,
		"bids":   bids,
		"asks":   asks,
	})
}

func (s *Server) handleGetOrder(c *gin.Context) {
	orderIDStr := c.Param("orderId")
	orderID, _ := strconv.ParseUint(orderIDStr, 10, 64)

	order, err := s.orderStore.GetOrderByID(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

func (s *Server) handleGetTrades(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol query parameter is required"})
		return
	}
	trades, err := s.tradeStore.GetTradesBySymbol(symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve trades"})
		return
	}
	c.JSON(http.StatusOK, trades)
}
