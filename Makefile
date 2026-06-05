.PHONY: up down restart logs status test seed

up:
	docker compose up --build -d

down:
	docker compose down -v

restart: down up

logs:
	docker compose logs -f

status:
	docker compose ps

test:
	docker run --rm -v .:/app -w /app golang:1.24-alpine go test -v -cover ./...

seed:
	@echo "Sending seed event: payment_success (User 101, Amount 499.99)"
	curl -i -X POST http://localhost:18080/events \
		-H "Content-Type: application/json" \
		-d '{"user_id":"101","event_type":"payment_success","amount":499.99}'
	@echo "\nSending seed event: payment_success (User 102, Amount 1500.00)"
	curl -i -X POST http://localhost:18080/events \
		-H "Content-Type: application/json" \
		-d '{"user_id":"102","event_type":"payment_success","amount":1500.00}'
	@echo "\nSending seed event: user_signup (User 103)"
	curl -i -X POST http://localhost:18080/events \
		-H "Content-Type: application/json" \
		-d '{"user_id":"103","event_type":"user_signup","amount":0.0}'
	@echo "\nSending seed event: page_view (User 101)"
	curl -i -X POST http://localhost:18080/events \
		-H "Content-Type: application/json" \
		-d '{"user_id":"101","event_type":"page_view","amount":0.0}'
	@echo "\nSeed actions complete!"
