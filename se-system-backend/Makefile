APP_NAME := smart-home-backend
APP_ENTRY := ./cmd/server

.PHONY: tidy fmt run build

tidy:
	go mod tidy

fmt:
	gofmt -w ./cmd ./internal

run:
	go run $(APP_ENTRY)

build:
	mkdir -p bin
	go build -o ./bin/$(APP_NAME) $(APP_ENTRY)

