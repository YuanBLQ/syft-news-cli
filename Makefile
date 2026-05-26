# Cross-platform build & packaging for syft

APP_NAME := syft
BUILD_DIR := build
DIST_DIR := dist
NPM_DIR := npm
NPM_PACK_DIR := $(NPM_DIR)/dist
VERSION := $(shell cat version.txt)
GO_LDFLAGS := -X syft_cli/cmd.Version=$(VERSION)
NPM_PLATFORM_PACKAGES := \
	syft-cli-darwin-arm64 \
	syft-cli-darwin-x64 \
	syft-cli-linux-arm64 \
	syft-cli-linux-x64 \
	syft-cli-win32-x64
NPM_PUBLISH_WORKSPACES := $(addprefix packages/,$(NPM_PLATFORM_PACKAGES))

default: build

# Current platform build
build:
	mkdir -p $(BUILD_DIR)
	go build -ldflags "$(GO_LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)

# Clean
clean:
	rm -rf $(BUILD_DIR) $(DIST_DIR)
	rm -rf $(NPM_PACK_DIR)
	rm -f $(NPM_DIR)/packages/*/bin/$(APP_NAME) $(NPM_DIR)/packages/*/bin/$(APP_NAME).exe

# -------------------------
# Multi-platform builds
# -------------------------

build-linux-amd64:
	mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -ldflags "$(GO_LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64

build-linux-arm64:
	mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm64 go build -ldflags "$(GO_LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)-linux-arm64

build-macos-amd64:
	mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(GO_LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)-macos-amd64

build-macos-arm64:
	mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(GO_LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)-macos-arm64

build-windows-amd64:
	mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 go build -ldflags "$(GO_LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe

# Build all
build-all: \
	build-linux-amd64 \
	build-linux-arm64 \
	build-macos-amd64 \
	build-macos-arm64 \
	build-windows-amd64

# -------------------------
# Packaging
# -------------------------

package: build-all
	mkdir -p $(DIST_DIR)
	tar -czf $(DIST_DIR)/$(APP_NAME)-linux-amd64.tar.gz -C $(BUILD_DIR) $(APP_NAME)-linux-amd64
	tar -czf $(DIST_DIR)/$(APP_NAME)-linux-arm64.tar.gz -C $(BUILD_DIR) $(APP_NAME)-linux-arm64
	tar -czf $(DIST_DIR)/$(APP_NAME)-macos-amd64.tar.gz -C $(BUILD_DIR) $(APP_NAME)-macos-amd64
	tar -czf $(DIST_DIR)/$(APP_NAME)-macos-arm64.tar.gz -C $(BUILD_DIR) $(APP_NAME)-macos-arm64
	zip -j $(DIST_DIR)/$(APP_NAME)-windows-amd64.zip $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe

npm-stage: build-all
	cd $(NPM_DIR) && npm pkg set version=$(VERSION)
	cd $(NPM_DIR) && npm pkg set "optionalDependencies.@orionarm/syft-cli-darwin-arm64=$(VERSION)"
	cd $(NPM_DIR) && npm pkg set "optionalDependencies.@orionarm/syft-cli-darwin-x64=$(VERSION)"
	cd $(NPM_DIR) && npm pkg set "optionalDependencies.@orionarm/syft-cli-linux-arm64=$(VERSION)"
	cd $(NPM_DIR) && npm pkg set "optionalDependencies.@orionarm/syft-cli-linux-x64=$(VERSION)"
	cd $(NPM_DIR) && npm pkg set "optionalDependencies.@orionarm/syft-cli-win32-x64=$(VERSION)"
	cd $(NPM_DIR) && for pkg in $(NPM_PLATFORM_PACKAGES); do npm pkg set version=$(VERSION) --workspace packages/$$pkg; done
	cp $(BUILD_DIR)/$(APP_NAME)-macos-arm64 $(NPM_DIR)/packages/syft-cli-darwin-arm64/bin/$(APP_NAME)
	chmod +x $(NPM_DIR)/packages/syft-cli-darwin-arm64/bin/$(APP_NAME)
	cp $(BUILD_DIR)/$(APP_NAME)-macos-amd64 $(NPM_DIR)/packages/syft-cli-darwin-x64/bin/$(APP_NAME)
	chmod +x $(NPM_DIR)/packages/syft-cli-darwin-x64/bin/$(APP_NAME)
	cp $(BUILD_DIR)/$(APP_NAME)-linux-arm64 $(NPM_DIR)/packages/syft-cli-linux-arm64/bin/$(APP_NAME)
	chmod +x $(NPM_DIR)/packages/syft-cli-linux-arm64/bin/$(APP_NAME)
	cp $(BUILD_DIR)/$(APP_NAME)-linux-amd64 $(NPM_DIR)/packages/syft-cli-linux-x64/bin/$(APP_NAME)
	chmod +x $(NPM_DIR)/packages/syft-cli-linux-x64/bin/$(APP_NAME)
	cp $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe $(NPM_DIR)/packages/syft-cli-win32-x64/bin/$(APP_NAME).exe

npm-publish: npm-stage
	cd $(NPM_DIR) && for pkg in $(NPM_PUBLISH_WORKSPACES); do npm publish --workspace $$pkg; done
	cd $(NPM_DIR) && npm publish

npm-publish-dry-run: npm-stage
	cd $(NPM_DIR) && for pkg in $(NPM_PUBLISH_WORKSPACES); do npm publish --dry-run --workspace $$pkg; done
	cd $(NPM_DIR) && npm publish --dry-run

npm-pack: npm-stage
	mkdir -p $(NPM_PACK_DIR)
	cd $(NPM_DIR) && for pkg in $(NPM_PUBLISH_WORKSPACES); do npm pack --workspace $$pkg --pack-destination dist; done
	cd $(NPM_DIR) && npm pack --pack-destination dist

.PHONY: \
	default build clean \
	build-all \
	build-linux-amd64 build-linux-arm64 \
	build-macos-amd64 build-macos-arm64 \
	build-windows-amd64 \
	package \
	npm-stage npm-publish npm-publish-dry-run npm-pack
