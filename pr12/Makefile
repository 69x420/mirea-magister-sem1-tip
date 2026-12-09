APP ?= notes-api

.PHONY: run build swagger test vet fmt clean

run:
	go run ./cmd/api

build:
	go build -o bin/$(APP) ./cmd/api

swagger:
	swag init -g cmd/api/main.go -o docs

test:
	go test -v ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

clean:
	rm -rf bin
