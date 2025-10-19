package chain

import (
	"context"
	"fmt"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
)

// TransferSOL 构造并发送原生SOL转账交易
func (c *Client) TransferSOL(
	ctx context.Context,
	from solana.PrivateKey,
	to solana.PublicKey,
	lamports uint64,
) (solana.Signature, error) {
	// 获取最新区块哈希
	recent, err := c.rpcClient.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return solana.Signature{}, fmt.Errorf("failed to get latest blockhash: %w", err)
	}

	// 构造转账指令
	instruction := system.NewTransferInstruction(
		lamports,
		from.PublicKey(),
		to,
	).Build()

	// 创建交易
	tx, err := solana.NewTransaction(
		[]solana.Instruction{instruction},
		recent.Value.Blockhash,
		solana.TransactionPayer(from.PublicKey()),
	)
	if err != nil {
		return solana.Signature{}, fmt.Errorf("failed to create transaction: %w", err)
	}

	// 签名交易
	_, err = tx.Sign(
		func(key solana.PublicKey) *solana.PrivateKey {
			if from.PublicKey().Equals(key) {
				return &from
			}
			return nil
		},
	)
	if err != nil {
		return solana.Signature{}, fmt.Errorf("failed to sign transaction: %w", err)
	}

	// 发送交易
	sig, err := c.rpcClient.SendTransaction(ctx, tx)
	if err != nil {
		return solana.Signature{}, fmt.Errorf("failed to send transaction: %w", err)
	}

	fmt.Printf("Transfer transaction sent!\n")
	fmt.Printf("Signature: %s\n", sig)
	fmt.Printf("From: %s\n", from.PublicKey().String())
	fmt.Printf("To: %s\n", to.String())
	fmt.Printf("Amount: %d lamports (%.9f SOL)\n", lamports, float64(lamports)/1e9)
	
	return sig, nil
}

// WaitForConfirmation 等待交易确认
func (c *Client) WaitForConfirmation(ctx context.Context, sig solana.Signature) error {
	fmt.Printf("Waiting for confirmation of transaction: %s\n", sig)
	
	// 轮询交易状态直到确认
	maxRetries := 30
	for i := 0; i < maxRetries; i++ {
		// 获取签名状态
		statuses, err := c.rpcClient.GetSignatureStatuses(ctx, true, sig)
		if err != nil {
			return fmt.Errorf("failed to get signature status: %w", err)
		}

		if len(statuses.Value) > 0 && statuses.Value[0] != nil {
			status := statuses.Value[0]
			
			// 检查确认状态
			if status.ConfirmationStatus == rpc.ConfirmationStatusFinalized {
				fmt.Printf("Transaction confirmed: %s\n", sig)
				return nil
			}
			
			if status.Err != nil {
				return fmt.Errorf("transaction failed: %v", status.Err)
			}
		}

		// 等待一秒后重试
		fmt.Printf(".")
		time.Sleep(1 * time.Second)
	}

	return fmt.Errorf("timeout waiting for confirmation")
}

// GetTransactionStatus 获取交易状态
func (c *Client) GetTransactionStatus(ctx context.Context, sig solana.Signature) (*rpc.GetTransactionResult, error) {
	tx, err := c.rpcClient.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{
		Encoding: solana.EncodingBase64,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	if tx == nil {
		fmt.Printf("Transaction not found: %s\n", sig)
		return nil, nil
	}

	fmt.Printf("Transaction: %s\n", sig)
	fmt.Printf("Slot: %d\n", tx.Slot)
	fmt.Printf("Block time: %v\n", tx.BlockTime)
	if tx.Meta != nil {
		fmt.Printf("Status: ")
		if tx.Meta.Err != nil {
			fmt.Printf("Failed - %v\n", tx.Meta.Err)
		} else {
			fmt.Printf("Success\n")
		}
		fmt.Printf("Fee: %d lamports\n", tx.Meta.Fee)
	}
	
	return tx, nil
}

// BuildTransferTransaction 构造转账交易（不发送）
func BuildTransferTransaction(
	from solana.PublicKey,
	to solana.PublicKey,
	lamports uint64,
	recentBlockhash solana.Hash,
) (*solana.Transaction, error) {
	// 构造转账指令
	instruction := system.NewTransferInstruction(
		lamports,
		from,
		to,
	).Build()

	// 创建交易
	tx, err := solana.NewTransaction(
		[]solana.Instruction{instruction},
		recentBlockhash,
		solana.TransactionPayer(from),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return tx, nil
}
