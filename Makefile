.PHONY: help setup build test clean run-query run-listener run-examples

# 默认目标
help:
	@echo "Solana Go Development - Available Commands"
	@echo "==========================================="
	@echo ""
	@echo "  make setup          - 设置开发环境"
	@echo "  make build          - 编译所有程序"
	@echo "  make test           - 运行测试"
	@echo "  make run-query      - 运行区块查询示例"
	@echo "  make run-listener   - 运行事件监听服务"
	@echo "  make run-examples   - 运行基础示例"
	@echo "  make clean          - 清理编译文件"
	@echo "  make fmt            - 格式化代码"
	@echo "  make deps           - 下载依赖"
	@echo ""

# 设置开发环境
setup:
	@echo "Setting up development environment..."
	@chmod +x scripts/setup.sh
	@bash scripts/setup.sh

# 下载依赖
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "✓ Dependencies downloaded"

# 格式化代码
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "✓ Code formatted"

# 编译所有程序
build: deps
	@echo "Building all programs..."
	@mkdir -p bin
	@go build -o bin/block_query cmd/block_query/main.go
	@go build -o bin/transfer cmd/transfer/main.go
	@go build -o bin/event_listener cmd/event_listener/main.go
	@go build -o bin/basic_usage examples/basic_usage.go
	@echo "✓ All programs built successfully"

# 运行测试
test:
	@echo "Running tests..."
	@chmod +x scripts/test.sh
	@bash scripts/test.sh

# 运行区块查询
run-query:
	@echo "Running block query..."
	@go run cmd/block_query/main.go

# 运行事件监听（槽位更新模式）
run-listener:
	@echo "Running event listener (slot mode)..."
	@LISTEN_MODE=slot go run cmd/event_listener/main.go

# 运行基础示例
run-examples:
	@echo "Running basic examples..."
	@go run examples/basic_usage.go

# 清理编译文件
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f /tmp/test_*
	@echo "✓ Cleaned"

# 检查代码质量
vet:
	@echo "Running go vet..."
	@go vet ./...
	@echo "✓ No issues found"

# 显示项目信息
info:
	@echo "Project Information"
	@echo "==================="
	@echo "Go version: $$(go version)"
	@echo "Solana CLI: $$(solana --version 2>/dev/null || echo 'Not installed')"
	@echo "Project path: $$(pwd)"
	@echo ""
	@echo "Project structure:"
	@tree -L 2 -I 'bin|.git' || ls -R
