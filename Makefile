GOFLAGS=
ifeq (1,${RELEASE})
	GOFLAGS:=$(GOFLAGS) -buildvcs=false -trimpath -ldflags "-s -w"
endif
EXE:=$(shell go env GOEXE)

all: check build test

check:
	go fmt ./...
	go vet ./...

build:
	CGO_ENABLED=1 go build $(GOFLAGS) -o bump-license-year$(EXE) .

test:
	go test ./...
	./test.sh

clean:
	go clean ./...
	rm -f bump-license-year bump-license-year.exe

.PHONY: all check build test clean
