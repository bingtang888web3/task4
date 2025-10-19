#!/bin/bash

# Solana项目测试脚本

echo "=== Solana Project Testing ==="
echo

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试计数器
PASSED=0
FAILED=0

# 测试函数
run_test() {
    local test_name=$1
    local test_command=$2
    
    echo -e "${YELLOW}Testing: $test_name${NC}"
    if eval "$test_command" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ PASSED${NC}"
        ((PASSED++))
    else
        echo -e "${RED}✗ FAILED${NC}"
        ((FAILED++))
    fi
    echo
}

# 1. 代码编译测试
echo "1. Code Compilation Tests"
echo "-------------------------"
run_test "Build block_query" "go build -o /tmp/test_block_query cmd/block_query/main.go"
run_test "Build transfer" "go build -o /tmp/test_transfer cmd/transfer/main.go"
run_test "Build event_listener" "go build -o /tmp/test_event_listener cmd/event_listener/main.go"
run_test "Build examples" "go build -o /tmp/test_basic_usage examples/basic_usage.go"
echo

# 2. 包导入测试
echo "2. Package Import Tests"
echo "-----------------------"
run_test "Import chain package" "go list -f '{{.ImportPath}}' ./pkg/chain"
run_test "Import events package" "go list -f '{{.ImportPath}}' ./pkg/events"
echo

# 3. 代码格式检查
echo "3. Code Format Tests"
echo "--------------------"
run_test "Go fmt check" "test -z \$(gofmt -l .)"
run_test "Go vet check" "go vet ./..."
echo

# 4. 功能测试
echo "4. Functional Tests"
echo "-------------------"

# 测试基本示例
run_test "Run basic usage examples" "timeout 30s go run examples/basic_usage.go"

# 测试区块查询
run_test "Run block query" "timeout 30s go run cmd/block_query/main.go"

echo

# 5. 清理
echo "5. Cleanup"
echo "----------"
rm -f /tmp/test_*
echo "✓ Cleanup complete"
echo

# 输出总结
echo "=== Test Summary ==="
echo -e "Total tests: $((PASSED + FAILED))"
echo -e "${GREEN}Passed: $PASSED${NC}"
echo -e "${RED}Failed: $FAILED${NC}"
echo

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}All tests passed! ✓${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed! ✗${NC}"
    exit 1
fi
