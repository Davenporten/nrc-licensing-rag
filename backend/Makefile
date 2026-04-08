BINARY=server
MODULE=github.com/ray-clinton/smc-backend

.PHONY: build run test lint tidy docker e2e clean

build:
	go build -o bin/$(BINARY) ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./... -v -count=1

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

docker:
	docker build -t nrc-col-backend:latest .

e2e:
	bash ../scripts/test-e2e.sh

clean:
	rm -rf bin/ data/results/ data/jobs/ data/strength_results/
