APP      := plugin-dev
MODULE   := github.com/Inflowenger/plugin-dev-cli
CMD      := ./cmd/plugin-dev
DIST     := dist
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X github.com/Inflowenger/plugin-dev-cli/internal/cmd.Version=$(VERSION)

.PHONY: build install tidy test release clean

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(APP) $(CMD)

install:
	go install -ldflags "$(LDFLAGS)" $(CMD)

tidy:
	go mod tidy

test:
	go test ./...

# Cross-compile downloadable binaries for common platforms.
release: clean
	@mkdir -p $(DIST)
	@set -e; \
	for os in linux darwin windows; do \
	  for arch in amd64 arm64; do \
	    out="$(DIST)/$(APP)-$(VERSION)-$$os-$$arch"; \
	    if [ "$$os" = windows ]; then out="$$out.exe"; fi; \
	    echo "building $$out"; \
	    CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -ldflags "$(LDFLAGS)" -o $$out $(CMD); \
	  done; \
	done
	@cd $(DIST) && sha256sum $(APP)-* > SHA256SUMS
	@ls -la $(DIST)

clean:
	rm -rf bin $(DIST)
