package main

import (
	"log"

	"github.com/GavnishCarousell/order-matching-system/internal/api"
	"github.com/GavnishCarousell/order-matching-system/internal/config"
	"github.com/GavnishCarousell/order-matching-system/internal/engine"
	"github.com/GavnishCarousell/order-matching-system/internal/storage"
)

func main() {
	cfg := config.LoadConfig()

	db, err := storage.NewMySQLStorage(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	orderStore := storage.NewOrderStore(db)
	tradeStore := storage.NewTradeStore(db)
	matchingEngine := engine.NewMatchingEngine(db, orderStore, tradeStore)
	if err := matchingEngine.LoadOrders(); err != nil {
		log.Fatalf("Failed to load orders: %v", err)
	}
	server := api.NewServer(db, matchingEngine, tradeStore)

	if err := server.Start(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
