.PHONY: build install test lint clean

BINARY  := devctl
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags="-s -w -X github.com/abhaychaurasiya/devctl/cmd.Version=$(VERSION)"

build:
	go build $(LDFLAGS) -o $(BINARY) .

install: build
	cp $(BINARY) /usr/local/bin/$(BINARY)
	@echo "Installed devctl to /usr/local/bin"

test:
	go test ./... -v -count=1

lint:
	go vet ./...

clean:
	rm -f $(BINARY)

tidy:
	go mod tidy
