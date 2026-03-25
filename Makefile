.PHONY: build test clean

build:
	go build -o bin/trace-guardian ./...

test:
	go test ./...

clean:
	rm -rf bin/
