.PHONY: build test vet check

build:
	go build ./cmd/...

test:
	go test ./...

vet:
	go vet ./...

check: build test vet
