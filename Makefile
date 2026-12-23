.PHONY: build build-all test clean

BIN_DIR := bin

test:
	go vet ./...
	go test -race -count=1 ./...
	node --check internal/hub/dist/app.js

build:
	@mkdir -p $(BIN_DIR)
	go build -ldflags="-s -w" -o $(BIN_DIR)/topos ./cmd/topos
	go build -ldflags="-s -w" -o $(BIN_DIR)/toposd ./cmd/toposd

build-all:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w" -o $(BIN_DIR)/topos-darwin-arm64 ./cmd/topos
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w" -o $(BIN_DIR)/toposd-darwin-arm64 ./cmd/toposd
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w" -o $(BIN_DIR)/topos-linux-amd64 ./cmd/topos
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w" -o $(BIN_DIR)/toposd-linux-amd64 ./cmd/toposd
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o $(BIN_DIR)/toposd-windows-amd64.exe ./cmd/toposd

clean:
	rm -rf $(BIN_DIR)
