BACKEND_DIR := backend
DIST_DIR := dist
APP := ibf

.PHONY: build build-dev build-prod build-prod-binary dev-build frontend-build production-build openapi test test-unit test-integration

build: build-dev

dev-build: build-dev

production-build: build-prod

build-dev: openapi | $(DIST_DIR)
	go -C $(BACKEND_DIR) build -o ../$(DIST_DIR)/$(APP)-dev ./cmd

build-prod: openapi frontend-build

build-prod build-prod-binary: | $(DIST_DIR)
	CGO_ENABLED=0 go -C $(BACKEND_DIR) build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o ../$(DIST_DIR)/$(APP) ./cmd

frontend-build:
	npm --prefix frontend ci
	npm --prefix frontend run build -- --emptyOutDir --outDir ../backend/internal/webui/assets/dist

openapi:
	go -C $(BACKEND_DIR) generate ./cmd

test:
	go -C $(BACKEND_DIR) test -tags=integration ./...

$(DIST_DIR):
	mkdir -p $(DIST_DIR)
