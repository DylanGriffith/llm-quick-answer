.PHONY: build install clean

GOPATH ?= $(shell go env GOPATH)
BINARY = lm

build:
	go build -o $(BINARY) .

install:
	go install -v .

clean:
	rm -f $(BINARY)
