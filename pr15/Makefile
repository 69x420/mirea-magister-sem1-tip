.PHONY: test cover cover-html bench tidy

tidy:
	go mod tidy

test:
	go test ./...

cover:
	go test -cover ./...

cover-html:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

bench:
	go test -bench . -benchmem ./internal/mathx
