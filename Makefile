.PHONY: build test clean

build:
	go build -o bin/trust-gate ./...

test:
	go test ./...

clean:
	rm -rf bin/
