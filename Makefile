BIN := fiber

install:
	go build -o $(PREFIX)/bin/$(BIN) ./cmd/fiberscript

build:
	go build -o $(BIN) ./cmd/fiberscript

run:
	go run ./cmd/fiberscript run example/hello.fs

test:
	go test ./...

clean:
	rm -f $(BIN)

.PHONY: install build run test clean
