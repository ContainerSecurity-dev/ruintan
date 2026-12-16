GO_IMAGE := golang:1.27
DEV_IMAGE := ruintan-dev
ARCH := $(shell uname -m | sed "s/x86_64/amd64/;s/aarch64/arm64/")
RUN := docker run --rm -v $(CURDIR):/src -w /src

.PHONY: image test test-backend test-frontend vet build package

image:
	docker build -f Dockerfile.dev -t $(DEV_IMAGE) .

vet:
	$(RUN) $(GO_IMAGE) go vet ./...

test-backend:
	$(RUN) $(GO_IMAGE) go test ./...

test-frontend:
	$(RUN) $(DEV_IMAGE) sh -c 'cd frontend && npm ci && npm test'

test: test-backend test-frontend

build:
	$(RUN) $(DEV_IMAGE) wails build -platform linux/$(ARCH)

package:
	$(RUN) $(DEV_IMAGE) sh packaging/build-all.sh
