package chain

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// Client 封装Solana RPC客户端
type Client struct {
	rpcClient *rpc.Client
	network   string
}

// NewClient 创建新的Solana客户端
func NewClient(network string) *Client {
	var endpoint string
	switch network {
	case "devnet":
		endpoint = rpc.DevNet_RPC
	case "testnet":
		endpoint = rpc.TestNet_RPC
	case "mainnet":
		endpoint = rpc.MainNetBeta_RPC
	default:
		endpoint = rpc.DevNet_RPC
	}

	return &Client{
		rpcClient: rpc.New(endpoint),
		network:   network,
	}
}

// GetRecentBlockhash 获取最新区块哈希
func (c *Client) GetRecentBlockhash(ctx context.Context) (*rpc.GetLatestBlockhashResult, error) {
	resp, err := c.rpcClient.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest blockhash: %w", err)
	}

	fmt.Printf("Latest blockhash: %s\n", resp.Value.Blockhash)
	fmt.Printf("Last valid block height: %d\n", resp.Value.LastValidBlockHeight)
	
	return resp, nil
}

// GetBalance 查询账户余额
func (c *Client) GetBalance(ctx context.Context, address string) (uint64, error) {
	pubKey, err := solana.PublicKeyFromBase58(address)
	if err != nil {
		return 0, fmt.Errorf("invalid public key: %w", err)
	}

	balance, err := c.rpcClient.GetBalance(
		ctx,
		pubKey,
		rpc.CommitmentFinalized,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get balance: %w", err)
	}

	fmt.Printf("Account: %s\n", address)
	fmt.Printf("Balance: %d lamports (%.9f SOL)\n", balance.Value, float64(balance.Value)/1e9)
	
	return balance.Value, nil
}

// GetBlockHeight 获取当前区块高度
func (c *Client) GetBlockHeight(ctx context.Context) (uint64, error) {
	height, err := c.rpcClient.GetBlockHeight(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return 0, fmt.Errorf("failed to get block height: %w", err)
	}

	fmt.Printf("Current block height: %d\n", height)
	return height, nil
}

// GetBlock 获取指定区块信息
func (c *Client) GetBlock(ctx context.Context, slot uint64) (*rpc.GetBlockResult, error) {
	// 使用maxSupportedTransactionVersion参数支持新版本交易
	maxSupportedTransactionVersion := uint64(0)
	block, err := c.rpcClient.GetBlockWithOpts(ctx, slot, &rpc.GetBlockOpts{
		MaxSupportedTransactionVersion: &maxSupportedTransactionVersion,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get block: %w", err)
	}

	fmt.Printf("Block slot: %d\n", slot)
	if block.BlockTime != nil {
		fmt.Printf("Block time: %v\n", *block.BlockTime)
	}
	fmt.Printf("Transaction count: %d\n", len(block.Transactions))
	
	return block, nil
}

// GetAccountInfo 获取账户详细信息
func (c *Client) GetAccountInfo(ctx context.Context, address string) (*rpc.GetAccountInfoResult, error) {
	pubKey, err := solana.PublicKeyFromBase58(address)
	if err != nil {
		return nil, fmt.Errorf("invalid public key: %w", err)
	}

	accountInfo, err := c.rpcClient.GetAccountInfo(ctx, pubKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get account info: %w", err)
	}

	if accountInfo.Value == nil {
		fmt.Printf("Account %s does not exist\n", address)
		return accountInfo, nil
	}

	fmt.Printf("Account: %s\n", address)
	fmt.Printf("Lamports: %d\n", accountInfo.Value.Lamports)
	fmt.Printf("Owner: %s\n", accountInfo.Value.Owner.String())
	fmt.Printf("Executable: %v\n", accountInfo.Value.Executable)
	fmt.Printf("Rent Epoch: %d\n", accountInfo.Value.RentEpoch)
	
	return accountInfo, nil
}

// GetRPCClient 获取底层RPC客户端
func (c *Client) GetRPCClient() *rpc.Client {
	return c.rpcClient
}
