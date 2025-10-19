package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"solana-task/pkg/chain"

	"github.com/gagliardetto/solana-go"
)

func main() {
	fmt.Println("=== Solana Transfer Demo ===\n")

	// 从环境变量获取配置
	network := os.Getenv("SOLANA_NETWORK")
	if network == "" {
		network = "devnet"
	}

	privateKeyStr := os.Getenv("SENDER_PRIVATE_KEY")
	if privateKeyStr == "" {
		fmt.Println("Error: SENDER_PRIVATE_KEY environment variable not set")
		fmt.Println("\nUsage:")
		fmt.Println("  export SENDER_PRIVATE_KEY=\"your_base58_private_key\"")
		fmt.Println("  export RECEIVER_ADDRESS=\"receiver_public_key\"")
		fmt.Println("  export TRANSFER_AMOUNT=\"1000000\"  # in lamports (optional, default: 1000000)")
		fmt.Println("  go run cmd/transfer/main.go")
		fmt.Println("\nTo generate a new keypair:")
		fmt.Println("  solana-keygen new --no-passphrase")
		os.Exit(1)
	}

	receiverAddress := os.Getenv("RECEIVER_ADDRESS")
	if receiverAddress == "" {
		fmt.Println("Error: RECEIVER_ADDRESS environment variable not set")
		os.Exit(1)
	}

	// 解析转账金额（lamports）
	amountStr := os.Getenv("TRANSFER_AMOUNT")
	if amountStr == "" {
		amountStr = "1000000" // 默认 0.001 SOL
	}
	amount, err := strconv.ParseUint(amountStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid transfer amount: %v", err)
	}

	// 解析私钥
	privateKey, err := solana.PrivateKeyFromBase58(privateKeyStr)
	if err != nil {
		log.Fatalf("Invalid private key: %v", err)
	}

	// 解析接收地址
	receiverPubKey, err := solana.PublicKeyFromBase58(receiverAddress)
	if err != nil {
		log.Fatalf("Invalid receiver address: %v", err)
	}

	// 创建客户端
	client := chain.NewClient(network)
	ctx := context.Background()

	fmt.Printf("Connected to Solana %s\n\n", network)

	// 检查发送者余额
	fmt.Println("Checking sender balance...")
	senderBalance, err := client.GetBalance(ctx, privateKey.PublicKey().String())
	if err != nil {
		log.Fatalf("Error getting sender balance: %v", err)
	}
	fmt.Println()

	if senderBalance < amount {
		log.Fatalf("Insufficient balance. Required: %d lamports, Available: %d lamports", amount, senderBalance)
	}

	// 构造并发送转账交易
	fmt.Println("Sending transfer transaction...")
	sig, err := client.TransferSOL(ctx, privateKey, receiverPubKey, amount)
	if err != nil {
		log.Fatalf("Error sending transfer: %v", err)
	}
	fmt.Println()

	// 等待交易确认
	fmt.Println("Waiting for transaction confirmation...")
	err = client.WaitForConfirmation(ctx, sig)
	if err != nil {
		log.Fatalf("Error confirming transaction: %v", err)
	}
	fmt.Println()

	// 获取交易状态
	fmt.Println("Getting transaction status...")
	_, err = client.GetTransactionStatus(ctx, sig)
	if err != nil {
		log.Printf("Warning: Could not get transaction status: %v", err)
	}
	fmt.Println()

	// 检查最终余额
	fmt.Println("Checking final balances...")
	fmt.Println("\nSender:")
	_, err = client.GetBalance(ctx, privateKey.PublicKey().String())
	if err != nil {
		log.Printf("Warning: Could not get sender balance: %v", err)
	}

	fmt.Println("\nReceiver:")
	_, err = client.GetBalance(ctx, receiverAddress)
	if err != nil {
		log.Printf("Warning: Could not get receiver balance: %v", err)
	}

	fmt.Println("\n=== Transfer completed successfully ===")
	fmt.Printf("View transaction: https://explorer.solana.com/tx/%s?cluster=%s\n", sig, network)
}
