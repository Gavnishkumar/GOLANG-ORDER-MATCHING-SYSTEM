#docker compose - step 1
docker-compose:
	docker-compose up -d

# migration up - step 2
migration-up:
	migrate -database "mysql://root:123456@tcp(localhost:3306)/orderbook_db" -path db/migrations up

#run service - step 3
run-service:
	go run cmd/server/main.go