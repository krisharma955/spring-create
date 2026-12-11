BINARY_NAME=spring-create
VERSION?=v1.0.0
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS=-ldflags "-s -w -X github.com/krisharma955/spring-create/cmd.Version=$(VERSION) -X github.com/krisharma955/spring-create/cmd.Commit=$(COMMIT) -X github.com/krisharma955/spring-create/cmd.BuildDate=$(DATE)"

.PHONY: all build build-all test vet clean install

all: vet test build

build:
	go build $(LDFLAGS) -o $(BINARY_NAME) .

build-all:
	mkdir -p dist
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-darwin-arm64 .
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-darwin-amd64 .
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-linux-amd64 .
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-windows-amd64.exe .
	cd dist && shasum -a 256 $(BINARY_NAME)-* > checksums.txt

test:
	go test -v ./...

vet:
	go vet ./...

clean:
	rm -f $(BINARY_NAME)
	rm -rf dist/

install:
	go install $(LDFLAGS) .
