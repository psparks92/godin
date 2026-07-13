APP := godin

.PHONY: run build test fmt vet lint check clean

run:
	go run ./cmd/$(APP) -config config.example.yaml

build:
	go build -o bin/$(APP) ./cmd/$(APP)

test:
	go test ./...

fmt:
	goimports -w .

vet:
	go vet ./...

lint:
	staticcheck ./...

check: fmt vet lint test

clean:
	rm -rf bin
