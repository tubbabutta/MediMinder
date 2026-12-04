.PHONY: run tidy build compose-up compose-down

tidy:
	go mod tidy

build:
	go build -o bin/mediminder ./cmd/server

run:
	go run ./cmd/server

compose-up:
	docker compose up --build

compose-down:
	docker compose down
