APP=ssh-script-manager

.PHONY: build build-agent test race lint fmt run docker-up docker-down

build:
	go build -trimpath -o bin/server ./cmd/server

build-agent:
	go build -trimpath -o bin/agent ./cmd/agent

test:
	go test ./...

race:
	go test -race ./...

fmt:
	gofmt -w cmd internal

run: build build-agent
	./bin/server

docker-up:
	docker compose up --build

docker-down:
	docker compose down

lint:
	golangci-lint run
