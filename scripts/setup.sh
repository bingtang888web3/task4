#!/bin/bash

# Solana开发环境设置脚本

echo "=== Solana Development Environment Setup ==="
echo

# 1. 检查Solana CLI是否安装
echo "1. Checking Solana CLI installation..."
if command -v solana &> /dev/null; then
    echo "✓ Solana CLI is installed"
    solana --version
else
    echo "✗ Solana CLI not found"
    echo "Installing Solana CLI..."
    sh -c "$(curl -sSfL https://release.anza.xyz/stable/install)"
    export PATH="$HOME/.local/share/solana/install/active_release/bin:$PATH"
fi
echo

# 2. 配置Solana网络
echo "2. Configuring Solana network..."
solana config set --url https://api.devnet.solana.com
echo "✓ Network set to devnet"
echo

# 3. 检查Go版本
echo "3. Checking Go installation..."
if command -v go &> /dev/null; then
    echo "✓ Go is installed"
    go version
else
    echo "✗ Go not found. Please install Go 1.21 or higher"
    exit 1
fi
echo

# 4. 下载依赖
echo "4. Downloading Go dependencies..."
go mod download
go mod tidy
echo "✓ Dependencies downloaded"
echo

# 5. 生成开发钱包（可选）
echo "5. Would you like to generate a development wallet? (y/n)"
read -r response
if [[ "$response" == "y" ]]; then
    echo "Generating new wallet..."
    WALLET_FILE="$HOME/.config/solana/devnet-wallet.json"
    mkdir -p "$(dirname "$WALLET_FILE")"
    solana-keygen new --no-passphrase -o "$WALLET_FILE"
    
    PUBKEY=$(solana-keygen pubkey "$WALLET_FILE")
    echo
    echo "✓ Wallet generated!"
    echo "Public Key: $PUBKEY"
    echo "Private Key saved to: $WALLET_FILE"
    echo
    echo "Getting devnet SOL..."
    solana airdrop 2 "$PUBKEY" --url devnet
    echo
    echo "Checking balance..."
    solana balance "$PUBKEY" --url devnet
fi
echo

# 6. 编译所有程序
echo "6. Building all programs..."
echo "Building block query..."
go build -o bin/block_query cmd/block_query/main.go
echo "✓ block_query built"

echo "Building transfer..."
go build -o bin/transfer cmd/transfer/main.go
echo "✓ transfer built"

echo "Building event listener..."
go build -o bin/event_listener cmd/event_listener/main.go
echo "✓ event_listener built"

echo "Building examples..."
go build -o bin/basic_usage examples/basic_usage.go
echo "✓ basic_usage built"
echo

echo "=== Setup Complete! ==="
echo
echo "Next steps:"
echo "1. Run examples: ./bin/basic_usage"
echo "2. Query blocks: ./bin/block_query"
echo "3. Listen to events: ./bin/event_listener"
echo
echo "For transfers, set environment variables:"
echo "  export SENDER_PRIVATE_KEY='your_private_key'"
echo "  export RECEIVER_ADDRESS='receiver_pubkey'"
echo "  ./bin/transfer"
echo
echo "Happy coding! 🚀"
