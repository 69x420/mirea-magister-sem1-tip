APP ?= db-opt-demo
API ?= notes-api
LOAD ?= loadtest

.PHONY: run build test bench vet fmt clean api loadtest

run:
	go run ./cmd/demo

api:
	go run ./cmd/api

build:
	go build -o bin/$(APP) ./cmd/demo
	go build -o bin/$(API) ./cmd/api
	go build -o bin/$(LOAD) ./cmd/loadtest

loadtest:
	./bin/$(LOAD) -url "http://127.0.0.1:8080/notes?mode=keyset&seen_at=2026-01-01T00:33:21Z&seen_id=2001&limit=20" -stats http://127.0.0.1:8080/stats -c 50 -d 15s

test:
	go test -v ./...

bench:
	go test -bench=. -benchmem ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

clean:
	rm -rf bin
