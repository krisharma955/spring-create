BINARY_NAME=spring-create
VERSION?=v0.1.0
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS=-ldflags "-X github.com/krisharma955/spring-create/cmd.Version=$(VERSION) -X github.com/krisharma955/spring-create/cmd.Commit=$(COMMIT) -X github.com/krisharma955/spring-create/cmd.BuildDate=$(DATE)"

.PHONY: all build test vet clean install

all: test build

build:
	go build $(LDFLAGS) -o $(BINARY_NAME) .

test:
	go test -v ./...

vet:
	go vet ./...

clean:
	rm -f $(BINARY_NAME)
	rm -rf dist/

install:
	go install $(LDFLAGS) .
