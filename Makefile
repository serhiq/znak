# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GORUN=$(GOCMD) run

# Linting
GOLINT=golangci-lint

# Binary name
BINARY_NAME=poc-znak

all: lint test

build:
	$(GOBUILD) -o $(BINARY_NAME) -v .

test:
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -func=coverage.out

lint:
	$(GOLINT) run ./...

lint-fix:
	$(GOLINT) run --fix ./...

clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f coverage.out

run:
	$(GORUN) .

dev:
	go run github.com/cosmtrek/air@v1.49.0

deps:
	$(GOGET) -v -d ./...
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

fmt:
	$(GOCMD) fmt ./...

vet:
	$(GOCMD) vet ./...

# Check for security issues
gosec:
	go install github.com/securego/gosec/v2/cmd/gosec@latest
	gosec -quiet ./...

.PHONY: all build test lint lint-fix clean run dev deps fmt vet gosec
