.PHONY: all linux windows dev run test-client deps clean

all: linux

linux:
	mkdir -p build
	cd desktop && GOOS=linux GOARCH=amd64 go build -o ../build/syncbridge .

windows:
	mkdir -p build
	cd desktop && GOOS=windows GOARCH=amd64 go build -o ../build/syncbridge.exe .

dev:
	mkdir -p build
	cd desktop && go build -o ../build/syncbridge-dev .

run:
	cd desktop && go run .

test-client:
	mkdir -p build
	cd desktop && go build -o ../build/test-client ./cmd/test_client/

deps:
	cd desktop && go mod tidy && go mod download

clean:
	rm -rf build/
