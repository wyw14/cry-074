.PHONY: deps migrate seed run test test-race vet web-install web-test web-build verify

deps:
	go mod download

migrate:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/migrate.ps1

seed: migrate

run:
	go run ./cmd/server

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

web-install:
	npm --prefix web ci

web-test:
	npm --prefix web test

web-build:
	npm --prefix web run build

verify: test test-race vet web-test web-build
