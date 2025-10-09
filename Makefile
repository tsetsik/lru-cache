.PHONY: deps unit_test

## Ensure all dependencies are up to date
deps:
	@go mod tidy && go mod download

## Run unit tests
unit_test:
	@go test -v ./...

