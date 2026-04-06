# Portable Makefile (POSIX-oriented; works with BSD make and GNU make).
GO ?= go
BIN ?= atlasunrank
CMD ?= ./cmd/atlasunrank

.PHONY: all test clean

all: $(BIN)

$(BIN):
	$(GO) build -o $(BIN) $(CMD)

test:
	$(GO) test ./...

clean:
	rm -f $(BIN)
