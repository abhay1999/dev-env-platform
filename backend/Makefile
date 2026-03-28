.PHONY: build test lint run docker-build

BINARY := devctl-backend
IMAGE  := ghcr.io/abhaychaurasiya/devctl-backend

build:
	go build -ldflags="-s -w" -o $(BINARY) .

test:
	go test ./... -v -count=1

lint:
	go vet ./...

run:
	go run .

docker-build:
	docker build -t $(IMAGE):latest .

tidy:
	go mod tidy
