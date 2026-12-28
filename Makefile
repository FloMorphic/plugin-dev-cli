APP      := ipd
MODULE   := github.com/Inflowenger/plugin-dev-cli
CMD      := ./cmd/ipd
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
# Emits both stable names (ipd-linux-amd64) for install.sh /releases/latest
# and versioned names (ipd-<ver>-linux-amd64) for archival.
release: clean
	@mkdir -p $(DIST)
	@set -e; \
	for os in linux darwin windows; do \
	  for arch in amd64 arm64; do \
	    ext=""; \
	    if [ "$$os" = windows ]; then ext=".exe"; fi; \
	    stable="$(DIST)/$(APP)-$$os-$$arch$$ext"; \
	    versioned="$(DIST)/$(APP)-$(VERSION)-$$os-$$arch$$ext"; \
	    echo "building $$stable"; \
	    CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -ldflags "$(LDFLAGS)" -o $$stable $(CMD); \
	    cp "$$stable" "$$versioned"; \
	  done; \
	done
	@printf '%s\n' "$(VERSION)" > $(DIST)/VERSION
	@cd $(DIST) && sha256sum $(APP)-* VERSION > SHA256SUMS
	@ls -la $(DIST)

clean:
	rm -rf bin $(DIST)
