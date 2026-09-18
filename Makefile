BINARY  := efx-next
PKG     := ./cmd/efx-next
DIST    := dist
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//')

ifeq ($(VERSION),)
VERSION := dev
endif

PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64

.PHONY: build test dist clean

build:
	go build -o $(BINARY) $(PKG)

test:
	go test ./...

# dist packs one release archive per platform into dist/: the binary with
# README and LICENSE alongside it, tar.gz for macOS and Linux, zip for Windows.
# CGO is off so every binary is static and cross-compiles from any machine.
dist:
	rm -rf $(DIST)
	@set -e; for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; \
		if [ "$$os" = windows ]; then bin="$(BINARY).exe"; else bin="$(BINARY)"; fi; \
		stage="$(DIST)/$(BINARY)_$(VERSION)_$${os}_$${arch}"; \
		archive="$(DIST)/$(BINARY)_$(VERSION)_$${os}_$${arch}"; \
		echo "building $${os}/$${arch}"; \
		mkdir -p "$$stage"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "-s -w" -o "$$stage/$$bin" $(PKG); \
		cp README.md LICENSE "$$stage/"; \
		if [ "$$os" = windows ]; then \
			zip -q -j "$$archive.zip" "$$stage/$$bin" "$$stage/README.md" "$$stage/LICENSE"; \
		else \
			tar -czf "$$archive.tar.gz" -C "$$stage" "$$bin" README.md LICENSE; \
		fi; \
		rm -rf "$$stage"; \
	done

clean:
	rm -rf $(DIST) $(BINARY)
