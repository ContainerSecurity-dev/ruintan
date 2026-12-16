DEV_IMAGE ?= ruintan-dev
ARCH := $(shell uname -m | sed "s/x86_64/amd64/;s/aarch64/arm64/")
BIN ?= build/bin/ruintan
DIST ?= dist
VERSION ?=
# Ubuntu 24.04 ships WebKitGTK 4.1 only; Wails defaults to the 4.0 API (See ADR-001.)
BUILD_TAGS := webkit2_41

HAVE_IMAGE = $(shell docker image inspect "$(DEV_IMAGE)" >/dev/null 2>&1 && echo yes || echo no)

define require_image
@if [ "$(HAVE_IMAGE)" != "yes" ]; then echo "dev image '$(DEV_IMAGE)' not found - run 'make image' first" >&2; exit 1; fi
endef

RUN = docker run --rm -v $(CURDIR):/src -w /src $(DEV_IMAGE)
# go vet/test load the whole module; main.go (WP1) embeds frontend/dist (WP2).
GO_PRECHECK = if [ ! -e frontend/dist ]; then mkdir -p frontend/dist; echo ci > frontend/dist/index.html; fi

.PHONY: image lint vet test test-backend test-frontend build package check clean

image:
	docker build -f Dockerfile.dev -t $(DEV_IMAGE) .

lint:
	$(require_image)
	$(RUN) shellcheck packaging/*.sh
	$(RUN) yamllint -d '{extends: default, rules: {line-length: disable, truthy: {check-keys: false}, document-start: disable, comments: {min-spaces-from-content: 1}}}' .github/workflows packaging/snap/snapcraft.yaml
	$(RUN) actionlint

vet:
	$(require_image)
	$(RUN) sh -c '$(GO_PRECHECK); go vet ./...'

test-backend:
	$(require_image)
	$(RUN) sh -c '$(GO_PRECHECK); go test ./...'

test-frontend:
	$(require_image)
	$(RUN) sh -c 'if [ ! -f frontend/package.json ]; then echo "frontend/ is missing - WP2 (wp/2-frontend) has not merged yet; nothing to test" >&2; exit 1; fi; cd frontend && npm ci && CI=true npm test'

test: test-backend test-frontend

build:
	$(require_image)
	$(RUN) sh -c 'if [ ! -f main.go ] || [ ! -f wails.json ] || [ ! -f frontend/package.json ]; then echo "main.go and wails.json come from WP1 (wp/1-backend), frontend/ from WP2 (wp/2-frontend); until both merge, wails build cannot run" >&2; exit 1; fi; wails build -tags $(BUILD_TAGS) -platform linux/$(ARCH)'

package:
	$(require_image)
	docker run --rm -v $(CURDIR):/src -w /src -e BIN=$(BIN) -e VERSION=$(VERSION) $(DEV_IMAGE) sh packaging/build-all.sh

check: lint vet test

clean:
	rm -rf $(DIST) build/bin
