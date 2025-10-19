package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"solana-task/pkg/events"
)

func main() {
	fmt.Println("=== Solana Event Listener Service ===\n")

	// 从环境变量获取网络配置
	network := os.Getenv("SOLANA_NETWORK")
	if network == "" {
		network = "devnet"
	}

	// 创建事件监听器
	listener, err := events.NewEventListener(network)
	if err != nil {
		log.Fatalf("Failed to create event listener: %v", err)
	}
	defer listener.Close()

	fmt.Printf("Connected to Solana %s WebSocket\n\n", network)

	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// 根据环境变量决定监听什么
	listenMode := os.Getenv("LISTEN_MODE")
	if listenMode == "" {
		listenMode = "slot" // 默认监听槽位更新
	}

	switch listenMode {
	case "signature":
		// 监听特定交易签名
		signature := os.Getenv("TRANSACTION_SIGNATURE")
		if signature == "" {
			fmt.Println("Error: TRANSACTION_SIGNATURE environment variable not set")
			fmt.Println("\nUsage for signature mode:")
			fmt.Println("  export LISTEN_MODE=\"signature\"")
			fmt.Println("  export TRANSACTION_SIGNATURE=\"your_transaction_signature\"")
			fmt.Println("  go run cmd/event_listener/main.go")
			os.Exit(1)
		}

		fmt.Printf("Listening for transaction: %s\n\n", signature)
		err = listener.SubscribeToSignature(ctx, signature)
		if err != nil {
			log.Fatalf("Failed to subscribe to signature: %v", err)
		}

	case "account":
		// 监听账户变化
		accountAddress := os.Getenv("ACCOUNT_ADDRESS")
		if accountAddress == "" {
			fmt.Println("Error: ACCOUNT_ADDRESS environment variable not set")
			fmt.Println("\nUsage for account mode:")
			fmt.Println("  export LISTEN_MODE=\"account\"")
			fmt.Println("  export ACCOUNT_ADDRESS=\"account_public_key\"")
			fmt.Println("  go run cmd/event_listener/main.go")
			os.Exit(1)
		}

		fmt.Printf("Listening for account updates: %s\n\n", accountAddress)
		err = listener.SubscribeToAccount(ctx, accountAddress)
		if err != nil {
			log.Fatalf("Failed to subscribe to account: %v", err)
		}

	case "slot":
		// 监听槽位更新
		fmt.Println("Listening for slot updates...\n")
		err = listener.SubscribeToSlot(ctx)
		if err != nil {
			log.Fatalf("Failed to subscribe to slots: %v", err)
		}

	case "demo":
		// 演示模式：同时监听多种事件
		fmt.Println("Demo mode: Listening to slot updates\n")
		err = listener.SubscribeToSlot(ctx)
		if err != nil {
			log.Fatalf("Failed to subscribe to slots: %v", err)
		}

		// 如果提供了账户地址，也监听账户
		if accountAddress := os.Getenv("ACCOUNT_ADDRESS"); accountAddress != "" {
			fmt.Printf("Also listening to account: %s\n\n", accountAddress)
			err = listener.SubscribeToAccount(ctx, accountAddress)
			if err != nil {
				log.Printf("Warning: Failed to subscribe to account: %v", err)
			}
		}

	default:
		fmt.Printf("Unknown listen mode: %s\n", listenMode)
		fmt.Println("Valid modes: signature, account, slot, demo")
		os.Exit(1)
	}

	// 打印使用说明
	fmt.Println("Event listener is running. Press Ctrl+C to stop.\n")
	fmt.Println("Available environment variables:")
	fmt.Println("  SOLANA_NETWORK         - Network to connect to (devnet/testnet/mainnet)")
	fmt.Println("  LISTEN_MODE            - Mode: signature/account/slot/demo")
	fmt.Println("  TRANSACTION_SIGNATURE  - Transaction signature to monitor")
	fmt.Println("  ACCOUNT_ADDRESS        - Account address to monitor")
	fmt.Println()

	// 等待中断信号
	select {
	case <-sigChan:
		fmt.Println("\nReceived interrupt signal, shutting down...")
		cancel()
	case <-ctx.Done():
		fmt.Println("\nContext cancelled, shutting down...")
	}

	// 给一点时间让清理完成
	time.Sleep(1 * time.Second)
	fmt.Println("=== Event listener stopped ===")
}
