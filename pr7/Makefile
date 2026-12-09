APP ?= server

.PHONY: run build test vet fmt tidy clean

run:
	PORT=8080 REDIS_ADDR=localhost:6379 go run ./cmd/server

build:
	go build -o bin/$(APP) ./cmd/server

test:
	go test ./... -count=1

vet:
	go vet ./...

fmt:
	gofmt -l -w .

tidy:
	go mod tidy

clean:
	rm -rf bin
