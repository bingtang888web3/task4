package events

import (
	"context"
	"fmt"
	"sync"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
)

// EventListener 事件监听器
type EventListener struct {
	wsClient *ws.Client
	network  string
	mu       sync.RWMutex
	subs     map[string]*ws.SignatureSubscription
}

// NewEventListener 创建新的事件监听器
func NewEventListener(network string) (*EventListener, error) {
	var endpoint string
	switch network {
	case "devnet":
		endpoint = rpc.DevNet_WS
	case "testnet":
		endpoint = rpc.TestNet_WS
	case "mainnet":
		endpoint = rpc.MainNetBeta_WS
	default:
		endpoint = rpc.DevNet_WS
	}

	ctx := context.Background()
	wsClient, err := ws.Connect(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to websocket: %w", err)
	}

	return &EventListener{
		wsClient: wsClient,
		network:  network,
		subs:     make(map[string]*ws.SignatureSubscription),
	}, nil
}

// SubscribeToSignature 订阅特定交易签名
func (e *EventListener) SubscribeToSignature(ctx context.Context, signature string) error {
	sig, err := solana.SignatureFromBase58(signature)
	if err != nil {
		return fmt.Errorf("invalid signature: %w", err)
	}

	sub, err := e.wsClient.SignatureSubscribe(
		sig,
		rpc.CommitmentFinalized,
	)
	if err != nil {
		return fmt.Errorf("failed to subscribe to signature: %w", err)
	}

	e.mu.Lock()
	e.subs[signature] = sub
	e.mu.Unlock()

	fmt.Printf("Subscribed to transaction: %s\n", signature)

	// 启动监听协程
	go e.listenToSignature(ctx, signature, sub)

	return nil
}

// listenToSignature 监听签名事件
func (e *EventListener) listenToSignature(ctx context.Context, signature string, sub *ws.SignatureSubscription) {
	defer func() {
		e.mu.Lock()
		delete(e.subs, signature)
		e.mu.Unlock()
		sub.Unsubscribe()
	}()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Context cancelled for signature: %s\n", signature)
			return
		case msg, ok := <-sub.Response():
			if !ok {
				fmt.Printf("Subscription closed for signature: %s\n", signature)
				return
			}
			
			e.handleSignatureNotification(signature, msg)
			return // 交易确认后退出
		case err := <-sub.Err():
			if err != nil {
				fmt.Printf("Error in signature subscription %s: %v\n", signature, err)
			}
			return
		}
	}
}

// handleSignatureNotification 处理签名通知
func (e *EventListener) handleSignatureNotification(signature string, msg *ws.SignatureResult) {
	fmt.Printf("\n=== Transaction Confirmed ===\n")
	fmt.Printf("Signature: %s\n", signature)
	fmt.Printf("Slot: %d\n", msg.Context.Slot)
	
	if msg.Value.Err != nil {
		fmt.Printf("Status: FAILED\n")
		fmt.Printf("Error: %v\n", msg.Value.Err)
	} else {
		fmt.Printf("Status: SUCCESS\n")
	}
	fmt.Printf("===========================\n\n")
}

// SubscribeToAccount 订阅账户变化
func (e *EventListener) SubscribeToAccount(ctx context.Context, address string) error {
	pubKey, err := solana.PublicKeyFromBase58(address)
	if err != nil {
		return fmt.Errorf("invalid public key: %w", err)
	}

	sub, err := e.wsClient.AccountSubscribe(
		pubKey,
		rpc.CommitmentFinalized,
	)
	if err != nil {
		return fmt.Errorf("failed to subscribe to account: %w", err)
	}

	fmt.Printf("Subscribed to account: %s\n", address)

	// 启动监听协程
	go e.listenToAccount(ctx, address, sub)

	return nil
}

// listenToAccount 监听账户事件
func (e *EventListener) listenToAccount(ctx context.Context, address string, sub *ws.AccountSubscription) {
	defer sub.Unsubscribe()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Context cancelled for account: %s\n", address)
			return
		case msg, ok := <-sub.Response():
			if !ok {
				fmt.Printf("Account subscription closed for: %s\n", address)
				return
			}
			
			e.handleAccountNotification(address, msg)
		case err := <-sub.Err():
			if err != nil {
				fmt.Printf("Error in account subscription %s: %v\n", address, err)
			}
			return
		}
	}
}

// handleAccountNotification 处理账户通知
func (e *EventListener) handleAccountNotification(address string, msg *ws.AccountResult) {
	fmt.Printf("\n=== Account Updated ===\n")
	fmt.Printf("Account: %s\n", address)
	fmt.Printf("Slot: %d\n", msg.Context.Slot)
	
	// msg.Value是结构体，不是指针
	fmt.Printf("Lamports: %d\n", msg.Value.Lamports)
	fmt.Printf("Owner: %s\n", msg.Value.Owner.String())
	fmt.Printf("Executable: %v\n", msg.Value.Executable)
	fmt.Printf("======================\n\n")
}

// SubscribeToSlot 订阅区块槽位更新
func (e *EventListener) SubscribeToSlot(ctx context.Context) error {
	sub, err := e.wsClient.SlotSubscribe()
	if err != nil {
		return fmt.Errorf("failed to subscribe to slots: %w", err)
	}

	fmt.Printf("Subscribed to slot updates\n")

	// 启动监听协程
	go e.listenToSlot(ctx, sub)

	return nil
}

// listenToSlot 监听区块槽位事件
func (e *EventListener) listenToSlot(ctx context.Context, sub *ws.SlotSubscription) {
	defer sub.Unsubscribe()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Context cancelled for slot subscription\n")
			return
		case msg, ok := <-sub.Response():
			if !ok {
				fmt.Printf("Slot subscription closed\n")
				return
			}
			
			e.handleSlotNotification(msg)
		case err := <-sub.Err():
			if err != nil {
				fmt.Printf("Error in slot subscription: %v\n", err)
			}
			return
		}
	}
}

// handleSlotNotification 处理槽位通知
func (e *EventListener) handleSlotNotification(msg *ws.SlotResult) {
	fmt.Printf("New Slot: %d | Parent: %d | Root: %d\n", 
		msg.Slot, msg.Parent, msg.Root)
}

// Close 关闭事件监听器
func (e *EventListener) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()

	// 取消所有订阅
	for sig, sub := range e.subs {
		sub.Unsubscribe()
		fmt.Printf("Unsubscribed from signature: %s\n", sig)
	}

	if e.wsClient != nil {
		e.wsClient.Close()
	}
}
