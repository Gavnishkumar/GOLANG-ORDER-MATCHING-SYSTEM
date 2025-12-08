package api

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"

	"github.com/GavnishCarousell/order-matching-system/internal/engine"
	"github.com/GavnishCarousell/order-matching-system/internal/storage"
)

type Server struct {
	router     *gin.Engine
	orderStore *storage.OrderStore
	engine     *engine.MatchingEngine
	tradeStore *storage.TradeStore
}

func NewServer(db *sql.DB, me *engine.MatchingEngine, ts *storage.TradeStore) *Server {
	orderStore := storage.NewOrderStore(db)
	server := &Server{
		orderStore: orderStore,
		engine:     me,
		tradeStore: ts,
	}
	router := gin.Default()

	router.POST("/orders", server.handlePlaceOrder)
	router.DELETE("/orders/:orderId", server.handleCancelOrder)
	router.GET("/orderbook", server.handleGetOrderBook)
	router.GET("/orders/:orderId", server.handleGetOrder)
	router.GET("/trades", server.handleGetTrades)
	server.router = router
	return server
}

func (s *Server) Start(address string) error {
	log.Printf("Server listening on %s", address)
	return s.router.Run(address)
}
