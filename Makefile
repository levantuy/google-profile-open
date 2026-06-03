APP_BIN=google-profile-open

.PHONY: run test migrate-up seed vet lint

run:
	go run ./cmd/app

test:
	go test ./... -v

migrate-up:
	go run ./cmd/migrate

seed:
	go run ./cmd/seed

vet:
	go vet ./...

lint:
	golangci-lint run
