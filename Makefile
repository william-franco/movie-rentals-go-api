.PHONY: run test swagger build smoke docker-build

BASE_URL ?= http://localhost:8092

SWAG ?= $(HOME)/go/bin/swag

run:
	go run ./cmd/api

test:
	go test ./... -race -count=1

swagger:
	$(SWAG) init -g cmd/api/main.go -o docs --parseDependency --parseInternal

build:
	go build -o bin/api ./cmd/api

docker-build:
	docker build -t movie-rentals-go-api:local .

smoke:
	BASE_URL=$(BASE_URL) bash scripts/e2e-smoke.sh