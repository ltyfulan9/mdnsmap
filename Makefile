.PHONY: test smoke fuzz build clean

APP=mdnsmap
BIN=bin/$(APP)

test:
	go test ./...

smoke:
	bash scripts/smoke.sh

fuzz:
	go test ./internal/mdns -run=^$$ -fuzz=FuzzDecodePacketDoesNotPanic -fuzztime=10s

build:
	mkdir -p bin
	go build -o $(BIN) ./cmd/mdnsmap

clean:
	rm -rf bin
