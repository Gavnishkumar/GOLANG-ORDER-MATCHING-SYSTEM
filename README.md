# GOLANG ORDER MATCHING SYSTEM

A simplified order matching engine built in Go, featuring a RESTful API, an in-memory matching engine with price-time priority, and state persistence using MySQL.

## Features

- **Order Types**: Supports Limit and Market orders for both Buy and Sell sides.
- **Matching Algorithm**: Implements a price-time priority (FIFO) matching logic.
- **Persistence**: All orders and trades are stored in a MySQL database.
- **Recovery**: The in-memory engine state is rebuilt from the database on startup.
- **Concurrency Safe**: The engine is designed to handle concurrent API requests safely.
- **RESTful API**: Provides endpoints for placing orders, canceling orders, and viewing the order book.

## Technologies Used

- **Language**: Go (Golang)
- **API Framework**: Gin
- **Database**: MySQL
- **Migrations**: golang-migrate/migrate
- **Driver**: go-sql-driver/mysql

## Setup and Installation

### Prerequisites

- Go (version 1.20+)
- Docker and Docker Compose (for running MySQL) or a local MySQL instance.
- `migrate` CLI tool. See installation instructions [here](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate).

### 1. Clone the Repository

```bash
  git clone https://github.com/GavnishCarousell/GOLANG-ORDER-MATCHING-SYSTEM.git
  cd GOLANG-ORDER-MATCHING-SYSTEM
```

### 2. Database Setup

The easiest way to run the required MySQL database is with Docker, Just run docker-compose.yml to run MySQL database container.

```bash
  # Start a MySQL container using compose
  docker-compose up -d
```

### 3. Run Migrations

Run the following command to create the `orders` and `trades` tables.

```bash
  migrate -database "mysql://root:123456@tcp(localhost:3306)/orderbook_db" -path db/migrations up
```

### 4. Run the Application

```bash
  go run ./cmd/server/main.go
```

The server will start and listen on `http://localhost:8080`.

## API Documentation

## Postman Workspace for Order Matching Engine

A dedicated Postman workspace has been created to help you explore, test, and interact with the APIs of the **Order Matching Engine**. This workspace includes a collection of pre-configured requests, detailed documentation, and sample responses to streamline your testing and integration process.

### Access the Workspace
You can access the Postman workspace using the following link:

**[Order Matching Engine Postman Workspace](https://.postman.co/workspace/order_matching_engine~bb035110-b08b-4db3-8af8-b739f7c09eff/request/41185082-64d6859c-a00f-4c2e-b4c9-d4978807ef02?action=share&creator=41185082&ctx=documentation)**

### Features
- **Pre-Configured Requests**: The workspace includes API requests with the required parameters and headers, making it easy to test endpoints.
- **Organized Collections**: All APIs are grouped into organized collections, ensuring a clear and structured view.
- **Detailed Documentation**: Each API request includes detailed descriptions and examples to assist with proper usage and understanding.
- **Sample Responses**: Example responses are provided to help you quickly validate output and troubleshoot issues.

### Getting Started
1. Log in to your Postman account if you haven't already.
2. Click on the link above to open the workspace.
3. Explore the organized collections and detailed documentation to learn more about each API.

This Postman workspace serves as a valuable resource for developers working with the Order Matching Engine. Use it to test APIs, understand their behavior.
### Place Order

- **Endpoint**: `POST /orders`
- **Description**: Submits a new buy or sell order.
- **Request Body**:
  ```json
  {
      "symbol": "BTC-USD",
      "side": "buy",
      "type": "limit",
      "quantity": "0.5",
      "price": "60000.00"
  }
  ```
- **Success Response**:
  ```json
  {
    "status": "success",
    "message": "Order placed successfully",
    "order_id": 123
  }
  ```

### Get Order Book

- **Endpoint**: `GET /orderbook?symbol=BTC-USD`
- **Description**: Retrieves a snapshot of the current order book for a symbol.
- **Success Response**:
  ```json
  {
    "symbol": "BTC-USD",
    "bids": [
        { "price": 59900.00, "quantity": 2.0 }
    ],
    "asks": [
        { "price": 60000.00, "quantity": 3.5 }
    ]
  }
  ```
### Get All Trades

- **Endpoint**: `GET /trades?symbol=BTC-USD`
- **Description**: Retrieves a snapshot of the all trades happened for the symbol.
- **Success Response**:
  ```json
  [
    {
        "id": 2,
        "symbol": "BTC-USD",
        "buy_order_id": 4,
        "sell_order_id": 3,
        "quantity": 5,
        "price": 30,
        "executed_at": "2025-09-15T18:08:23.923702Z"
    },
    {
        "id": 1,
        "symbol": "BTC-USD",
        "buy_order_id": 1,
        "sell_order_id": 2,
        "quantity": 5,
        "price": 30,
        "executed_at": "2025-09-15T17:04:01.636173Z"
    }
  ]
  ```
  
### Cancel Order

- **Endpoint**: `DELETE /orders/{orderId}`
- **Description**: Cancels an open or partially filled order.
- **Example**: `DELETE /orders/1`
- **Success Response**:
  ```json
  {
    "status": "success",
    "message": "Order canceled successfully"
  }
  ```