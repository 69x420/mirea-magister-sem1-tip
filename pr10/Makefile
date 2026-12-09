APP ?= server

.PHONY: run build vet fmt clean

run:
	go run ./cmd/server

build:
	go build -o bin/$(APP) ./cmd/server

vet:
	go vet ./...

fmt:
	gofmt -l -w .

clean:
	rm -rf bin
