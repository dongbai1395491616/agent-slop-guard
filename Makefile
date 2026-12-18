BINARY := asg
FULL_BINARY := agent-slop-guard
VERSION ?= 1.0.0
LDFLAGS := -s -w -X github.com/dongbai1395491616/agent-slop-guard/internal/version.Version=$(VERSION)

.PHONY: build test vet fmt dogfood install clean

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/asg
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/$(FULL_BINARY) ./cmd/agent-slop-guard

test:
	go test -race -v ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

dogfood: build
	./bin/$(BINARY) scan . --roast --lang en --fail-on low --max-slop-score 0

install: build
	mkdir -p $(HOME)/.local/bin
	cp bin/$(BINARY) $(HOME)/.local/bin/$(BINARY)
	cp bin/$(FULL_BINARY) $(HOME)/.local/bin/$(FULL_BINARY)

clean:
	rm -rf bin dist coverage.txt
