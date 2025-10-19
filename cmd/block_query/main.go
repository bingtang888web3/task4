package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"solana-task/pkg/chain"
)

func main() {
	fmt.Println("=== Solana Block Query Demo ===\n")

	// 从环境变量获取网络配置，默认为devnet
	network := os.Getenv("SOLANA_NETWORK")
	if network == "" {
		network = "devnet"
	}

	// 创建客户端
	client := chain.NewClient(network)
	ctx := context.Background()

	fmt.Printf("Connected to Solana %s\n\n", network)

	// 1. 获取最新区块哈希
	fmt.Println("1. Getting recent blockhash...")
	_, err := client.GetRecentBlockhash(ctx)
	if err != nil {
		log.Fatalf("Error getting recent blockhash: %v", err)
	}
	fmt.Println()

	// 2. 获取当前区块高度
	fmt.Println("2. Getting current block height...")
	height, err := client.GetBlockHeight(ctx)
	if err != nil {
		log.Fatalf("Error getting block height: %v", err)
	}
	fmt.Println()

	// 3. 获取指定区块信息
	if height > 0 {
		fmt.Printf("3. Getting block info for slot %d...\n", height)
		_, err = client.GetBlock(ctx, height)
		if err != nil {
			log.Printf("Warning: Could not get block info: %v", err)
		}
		fmt.Println()
	}

	// 4. 查询账户余额（使用一个已知的系统账户）
	// System Program的地址
	systemProgram := "11111111111111111111111111111111"
	fmt.Printf("4. Getting balance for System Program: %s...\n", systemProgram)
	_, err = client.GetBalance(ctx, systemProgram)
	if err != nil {
		log.Printf("Warning: Could not get balance: %v", err)
	}
	fmt.Println()

	// 5. 获取账户详细信息
	fmt.Printf("5. Getting account info for System Program...\n")
	_, err = client.GetAccountInfo(ctx, systemProgram)
	if err != nil {
		log.Printf("Warning: Could not get account info: %v", err)
	}
	fmt.Println()

	// 如果用户提供了自己的地址，也查询
	if userAddress := os.Getenv("USER_ADDRESS"); userAddress != "" {
		fmt.Printf("6. Getting balance for user address: %s...\n", userAddress)
		_, err = client.GetBalance(ctx, userAddress)
		if err != nil {
			log.Printf("Warning: Could not get balance: %v", err)
		}
		fmt.Println()
	}

	fmt.Println("=== Query completed successfully ===")
}
