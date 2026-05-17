.PHONY: run build proto tidy lint test

## Run the server locally
run:
	go run ./cmd/server

## Build binary
build:
	go build -o bin/server ./cmd/server

## Re-generate protobuf stubs
proto:
	protoc \
		--go_out=./pb --go_opt=paths=source_relative \
		--go-grpc_out=./pb --go-grpc_opt=paths=source_relative \
		proto/user/user.proto

## Tidy & download deps
tidy:
	go mod tidy

## Run tests
test:
	go test ./... -v -race

## Lint (requires golangci-lint)
lint:
	golangci-lint run ./...
