package main

import (
	"context"
	"fmt"
	"log"

	"solana-task/pkg/chain"
	"solana-task/pkg/events"

	"github.com/gagliardetto/solana-go"
)

func main() {
	fmt.Println("=== Solana Go SDK Basic Usage Examples ===\n")

	// 创建客户端
	client := chain.NewClient("devnet")
	ctx := context.Background()

	// 示例1: 查询区块信息
	fmt.Println("Example 1: Query Block Information")
	fmt.Println("-----------------------------------")
	blockHash, err := client.GetRecentBlockhash(ctx)
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Success! Blockhash: %s\n", blockHash.Value.Blockhash)
	}
	fmt.Println()

	// 示例2: 查询账户余额
	fmt.Println("Example 2: Query Account Balance")
	fmt.Println("----------------------------------")
	// 使用System Program作为示例
	systemProgram := "11111111111111111111111111111111"
	balance, err := client.GetBalance(ctx, systemProgram)
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Success! Balance: %d lamports (%.9f SOL)\n", balance, float64(balance)/1e9)
	}
	fmt.Println()

	// 示例3: 生成新钱包
	fmt.Println("Example 3: Generate New Wallet")
	fmt.Println("-------------------------------")
	privateKey := solana.NewWallet()
	fmt.Printf("Private Key: %s\n", privateKey.PrivateKey.String())
	fmt.Printf("Public Key: %s\n", privateKey.PublicKey().String())
	fmt.Printf("⚠️  IMPORTANT: Save your private key securely!\n")
	fmt.Println()

	// 示例4: 账户信息查询
	fmt.Println("Example 4: Get Account Information")
	fmt.Println("------------------------------------")
	accountInfo, err := client.GetAccountInfo(ctx, systemProgram)
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else if accountInfo.Value != nil {
		fmt.Printf("Success!\n")
		fmt.Printf("  Lamports: %d\n", accountInfo.Value.Lamports)
		fmt.Printf("  Owner: %s\n", accountInfo.Value.Owner.String())
		fmt.Printf("  Executable: %v\n", accountInfo.Value.Executable)
	}
	fmt.Println()

	// 示例5: 构造交易（不发送）
	fmt.Println("Example 5: Build Transaction (Without Sending)")
	fmt.Println("-----------------------------------------------")
	fromKey := solana.NewWallet()
	toKey := solana.NewWallet()
	
	tx, err := chain.BuildTransferTransaction(
		fromKey.PublicKey(),
		toKey.PublicKey(),
		1000000, // 0.001 SOL
		blockHash.Value.Blockhash,
	)
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Success! Transaction created\n")
		fmt.Printf("  Instructions: %d\n", len(tx.Message.Instructions))
		fmt.Printf("  From: %s\n", fromKey.PublicKey())
		fmt.Printf("  To: %s\n", toKey.PublicKey())
	}
	fmt.Println()

	// 示例6: 事件监听器初始化
	fmt.Println("Example 6: Initialize Event Listener")
	fmt.Println("-------------------------------------")
	listener, err := events.NewEventListener("devnet")
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Success! Event listener connected\n")
		listener.Close()
	}
	fmt.Println()

	fmt.Println("=== All examples completed ===")
	fmt.Println("\nNext steps:")
	fmt.Println("1. To send real transactions, you need SOL on devnet")
	fmt.Println("2. Get devnet SOL: solana airdrop 1 <YOUR_ADDRESS> --url devnet")
	fmt.Println("3. Set environment variables for transfer example")
	fmt.Println("4. Run: go run cmd/transfer/main.go")
}
