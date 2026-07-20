# 二进制名与输出目录
BINARY_NAME := exchange-rate-gather
DIST_DIR    := dist
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PACKAGE_NAME := $(BINARY_NAME)-$(VERSION)-linux-amd64

.PHONY: all build package clean

all: package

# 仅编译 Linux amd64（不依赖已提交的 go.sum，本地/CI 均可先 go mod tidy）
build:
	@mkdir -p $(DIST_DIR)
	go mod tidy
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o $(DIST_DIR)/$(BINARY_NAME) .
	@echo "built: $(DIST_DIR)/$(BINARY_NAME)"

# 打包：二进制 + config.yaml + README.md
package: build
	cp -f config.yaml README.md $(DIST_DIR)/
	cd $(DIST_DIR) && tar -czf $(PACKAGE_NAME).tar.gz $(BINARY_NAME) config.yaml README.md
	@echo "packed: $(DIST_DIR)/$(PACKAGE_NAME).tar.gz"

clean:
	rm -rf $(DIST_DIR)
	@echo "cleaned: $(DIST_DIR)"
