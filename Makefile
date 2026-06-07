.PHONY: run build test coverage lint tidy seed docker-build docker-run clean

APP_NAME=marketplace-backend
COVER_PROFILE=coverage.out
COVER_HTML=coverage.html

run:
	go run ./cmd

seed:
	go run cmd/seeder/main.go

build:
	CGO_ENABLED=0 go build -o bin/$(APP_NAME) ./cmd

tidy:
	go mod tidy

test:
	go test ./... -v

coverage:
	go test ./internal/... ./seeders/... ./tests/... -coverpkg=./internal/...,./seeders/... -coverprofile=$(COVER_PROFILE) -covermode=atomic
	go tool cover -html=$(COVER_PROFILE) -o $(COVER_HTML)
	go tool cover -func=$(COVER_PROFILE) | tail -n 1

lint:
	golangci-lint run ./...

docker-build:
	docker build -t $(APP_NAME):latest .

docker-run:
	docker run --rm -p 8080:8080 --env-file .env $(APP_NAME):latest

clean:
	rm -rf bin $(COVER_PROFILE) $(COVER_HTML)
