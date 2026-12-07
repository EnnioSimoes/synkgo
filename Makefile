BINARY_NAME := synkgo
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X github.com/EnnioSimoes/synkgo/cmd.Version=$(VERSION)

.PHONY: build install vet test test-integration clean

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY_NAME) .

install:
	go install -ldflags "$(LDFLAGS)" .

vet:
	go vet ./...

test:
	go test -race -v ./...

test-integration:
	go test -tags=integration -race -v ./internal/engine

clean:
	rm -f $(BINARY_NAME)
	rm -rf dist/
