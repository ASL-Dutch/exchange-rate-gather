# 二进制名与输出目录
BINARY_NAME := exchange-rate-gather
DIST_DIR   := dist

# 默认目标：生成 Linux 与 Windows 二进制
.PHONY: all build build-linux build-windows clean
all: build

build: build-linux build-windows
	@echo "done: $(DIST_DIR)/"

# Linux amd64
build-linux:
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 .
	@echo "built: $(DIST_DIR)/$(BINARY_NAME)-linux-amd64"

# Windows amd64
build-windows:
	@mkdir -p $(DIST_DIR)
	GOOS=windows GOARCH=amd64 go build -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe .
	@echo "built: $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe"

# 清理输出目录
clean:
	rm -rf $(DIST_DIR)
	@echo "cleaned: $(DIST_DIR)"
