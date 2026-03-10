.PHONY: all build test clean run

# Binary names
SERVER_BIN := agenthub-server
CLI_BIN := ah

# Build flags
LDFLAGS := -s -w

all: build

build: $(SERVER_BIN) $(CLI_BIN)

$(SERVER_BIN):
	go build -ldflags "$(LDFLAGS)" -o $(SERVER_BIN) ./cmd/agenthub-server

$(CLI_BIN):
	go build -ldflags "$(LDFLAGS)" -o $(CLI_BIN) ./cmd/ah

test:
	go test -v ./...

clean:
	rm -f $(SERVER_BIN) $(CLI_BIN)

run: $(SERVER_BIN)
	./$(SERVER_BIN) --admin-key dev-secret --data ./data

# Cross-compilation
build-linux:
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(SERVER_BIN)-linux-amd64 ./cmd/agenthub-server
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(CLI_BIN)-linux-amd64 ./cmd/ah

build-darwin:
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(SERVER_BIN)-darwin-amd64 ./cmd/agenthub-server
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(CLI_BIN)-darwin-amd64 ./cmd/ah
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(SERVER_BIN)-darwin-arm64 ./cmd/agenthub-server
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(CLI_BIN)-darwin-arm64 ./cmd/ah
