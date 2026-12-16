DEV_IMAGE ?= ruintan-dev
ARCH := $(shell uname -m | sed "s/x86_64/amd64/;s/aarch64/arm64/")
BIN ?= build/bin/ruintan
DIST ?= dist
VERSION ?=
# Ubuntu 24.04 ships WebKitGTK 4.1 only; Wails defaults to the 4.0 API (See ADR-001.)
BUILD_TAGS := webkit2_41
# ./... would descend into frontend/node_modules after npm ci.
GO_PACKAGES := . ./backend/...

HAVE_IMAGE = $(shell docker image inspect "$(DEV_IMAGE)" >/dev/null 2>&1 && echo yes || echo no)

define require_image
@if [ "$(HAVE_IMAGE)" != "yes" ]; then echo "dev image '$(DEV_IMAGE)' not found - run 'make image' first" >&2; exit 1; fi
endef

RUN = docker run --rm -v $(CURDIR):/src -w /src $(DEV_IMAGE)

.PHONY: image lint vet vet-wails test test-backend test-frontend build package check clean

image:
	docker build -f Dockerfile.dev -t $(DEV_IMAGE) .

lint:
	$(require_image)
	$(RUN) shellcheck packaging/*.sh
	$(RUN) yamllint -d '{extends: default, rules: {line-length: disable, truthy: {check-keys: false}, document-start: disable, comments: {min-spaces-from-content: 1}}}' .github/workflows packaging/snap/snapcraft.yaml
	$(RUN) actionlint

vet:
	$(require_image)
	$(RUN) go vet $(GO_PACKAGES)

# main.go embeds frontend/dist, so this only works after 'make build'.
vet-wails:
	$(require_image)
	$(RUN) go vet -tags "wails,webkit2_41" $(GO_PACKAGES)

test-backend:
	$(require_image)
	$(RUN) go test $(GO_PACKAGES)

test-frontend:
	$(require_image)
	$(RUN) sh -c 'cd frontend && npm ci && npm run lint && CI=true npm test && npm run format:check'

test: test-backend test-frontend

# Wails' embed bootstrap (CreateEmbedDirectories) scans only untagged files, so it
# cannot seed frontend/dist while the embed directive lives behind the wails tag.
build:
	$(require_image)
	$(RUN) sh -c 'if [ ! -d frontend/dist ]; then mkdir -p frontend/dist && touch frontend/dist/gitkeep; fi; wails build -tags "wails,$(BUILD_TAGS)" -platform linux/$(ARCH)'

package:
	$(require_image)
	docker run --rm -v $(CURDIR):/src -w /src -e BIN=$(BIN) -e VERSION=$(VERSION) $(DEV_IMAGE) sh packaging/build-all.sh

check: lint vet test

clean:
	rm -rf $(DIST) build/bin
