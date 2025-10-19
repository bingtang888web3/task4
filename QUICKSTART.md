# 快速开始指南

## 🚀 5分钟快速上手

### 1. 环境检查

确保已安装：
- Go 1.21+
- Solana CLI 3.0+

```bash
# 检查Go版本
go version

# 检查Solana CLI
export PATH="/home/bingtang888/.local/share/solana/install/active_release/bin:$PATH"
solana --version
```

### 2. 快速安装

```bash
# 进入项目目录
cd /home/bingtang888/solanaTask

# 安装依赖
make deps

# 编译所有程序
make build
```

### 3. 运行示例

#### 示例1：基础功能演示
```bash
# 运行所有基础示例
./bin/basic_usage

# 或使用Makefile
make run-examples
```

**输出示例**：
```
✓ 查询区块信息
✓ 查询账户余额  
✓ 生成新钱包
✓ 获取账户详情
✓ 构造交易
✓ 初始化事件监听器
```

#### 示例2：区块链数据查询
```bash
# 查询最新区块、余额等信息
./bin/block_query

# 或使用Makefile
make run-query
```

**功能**：
- ✓ 获取最新区块哈希
- ✓ 查询当前区块高度
- ✓ 获取区块详细信息
- ✓ 查询账户余额
- ✓ 获取账户元数据

#### 示例3：事件监听服务
```bash
# 监听槽位更新
LISTEN_MODE=slot ./bin/event_listener

# 或使用Makefile
make run-listener
```

**输出示例**：
```
Listening for slot updates...
New Slot: 403545820 | Parent: 403545819 | Root: 403545788
New Slot: 403545821 | Parent: 403545820 | Root: 403545789
...
```

**其他监听模式**：

```bash
# 监听特定交易
LISTEN_MODE=signature \
TRANSACTION_SIGNATURE=<your_tx_signature> \
./bin/event_listener

# 监听账户变化
LISTEN_MODE=account \
ACCOUNT_ADDRESS=<account_address> \
./bin/event_listener
```

### 4. 发送真实交易

#### 步骤1：生成测试钱包
```bash
# 生成新钱包
solana-keygen new --no-passphrase -o devnet-wallet.json

# 查看公钥
solana-keygen pubkey devnet-wallet.json
```

#### 步骤2：获取测试SOL
```bash
# 空投2个SOL到devnet
solana airdrop 2 $(solana-keygen pubkey devnet-wallet.json) --url devnet

# 检查余额
solana balance $(solana-keygen pubkey devnet-wallet.json) --url devnet
```

#### 步骤3：执行转账
```bash
# 获取私钥（Base58格式）
# 方法1: 使用solana-keygen
solana-keygen pubkey devnet-wallet.json  # 显示公钥

# 方法2: 编写简单脚本转换
# 注意：实际使用中需要安全地获取私钥

# 设置环境变量
export SENDER_PRIVATE_KEY="your_base58_private_key"
export RECEIVER_ADDRESS="receiver_public_key_here"
export TRANSFER_AMOUNT="1000000"  # 0.001 SOL

# 执行转账
./bin/transfer
```

**输出示例**：
```
Connected to Solana devnet

Checking sender balance...
Account: xxx
Balance: 2000000000 lamports (2.000000000 SOL)

Sending transfer transaction...
Transfer transaction sent!
Signature: xxx
From: xxx
To: xxx
Amount: 1000000 lamports (0.001000000 SOL)

Waiting for confirmation...
Transaction confirmed: xxx

✓ Transfer completed successfully
View transaction: https://explorer.solana.com/tx/xxx?cluster=devnet
```

## 📚 常用命令

### Makefile命令
```bash
make help          # 显示所有可用命令
make setup         # 完整环境设置（包括钱包生成）
make build         # 编译所有程序
make test          # 运行测试
make run-query     # 运行区块查询
make run-listener  # 运行事件监听
make run-examples  # 运行基础示例
make clean         # 清理编译文件
make fmt           # 格式化代码
```

### 直接运行命令
```bash
# 使用源码运行
go run cmd/block_query/main.go
go run cmd/transfer/main.go
go run cmd/event_listener/main.go
go run examples/basic_usage.go

# 使用编译后的二进制
./bin/block_query
./bin/transfer
./bin/event_listener
./bin/basic_usage
```

## 🔧 配置选项

### 网络切换
```bash
# 设置为devnet（默认）
export SOLANA_NETWORK=devnet

# 设置为testnet
export SOLANA_NETWORK=testnet

# 设置为mainnet
export SOLANA_NETWORK=mainnet
```

### 转账配置
```bash
# 必需配置
export SENDER_PRIVATE_KEY="xxx"      # Base58格式私钥
export RECEIVER_ADDRESS="xxx"        # 接收者公钥

# 可选配置
export TRANSFER_AMOUNT="1000000"     # 转账金额（lamports）
export SOLANA_NETWORK="devnet"       # 网络选择
```

### 事件监听配置
```bash
# 监听模式选择
export LISTEN_MODE="slot"            # slot/signature/account/demo

# 特定模式配置
export TRANSACTION_SIGNATURE="xxx"   # 用于signature模式
export ACCOUNT_ADDRESS="xxx"         # 用于account模式
```

## 📖 学习路径

### 1. 初学者
1. ✅ 运行 `make run-examples` 了解基础功能
2. ✅ 阅读 `docs/transaction-lifecycle.md` 理解交易流程
3. ✅ 运行 `make run-query` 查询链上数据
4. ✅ 阅读代码注释学习API使用

### 2. 进阶开发者
1. ✅ 阅读 `docs/bpf-loader.md` 理解程序执行
2. ✅ 阅读 `docs/account-model-comparison.md` 对比架构
3. ✅ 修改 `pkg/chain/client.go` 添加新功能
4. ✅ 开发自己的事件监听逻辑

### 3. 实战项目
1. ✅ 完成真实转账操作
2. ✅ 实现自动化交易机器人
3. ✅ 开发链上数据分析工具
4. ✅ 集成到现有应用中

## 🐛 常见问题

### Q1: 编译失败
```bash
# 清理并重新下载依赖
make clean
rm go.sum
go mod download
go mod tidy
make build
```

### Q2: 连接超时
```bash
# 检查网络连接
ping api.devnet.solana.com

# 尝试切换RPC节点
export SOLANA_NETWORK=devnet
```

### Q3: 交易失败
```bash
# 检查余额是否足够
solana balance <address> --url devnet

# 获取更多测试SOL
solana airdrop 2 <address> --url devnet
```

### Q4: 找不到solana命令
```bash
# 添加到PATH
export PATH="/home/bingtang888/.local/share/solana/install/active_release/bin:$PATH"

# 或添加到.bashrc永久生效
echo 'export PATH="/home/bingtang888/.local/share/solana/install/active_release/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

## 📁 项目结构速查

```
solanaTask/
├── cmd/                 # 可执行程序入口
│   ├── block_query/    # 区块查询工具
│   ├── transfer/       # 转账工具
│   └── event_listener/ # 事件监听服务
├── pkg/                # 核心功能库
│   ├── chain/         # 链交互封装
│   └── events/        # 事件处理封装
├── docs/              # 技术文档
├── examples/          # 示例代码
├── scripts/           # 工具脚本
├── bin/               # 编译输出（自动生成）
├── Makefile           # 构建工具
├── README.md          # 项目说明
├── ASSIGNMENT.md      # 作业报告
└── QUICKSTART.md      # 本文件
```

## 🎯 下一步

1. **阅读文档**：
   - `README.md` - 项目概览
   - `ASSIGNMENT.md` - 完整作业报告
   - `docs/` - 技术深度文档

2. **运行测试**：
   ```bash
   make test
   ```

3. **查看示例**：
   ```bash
   ls -la examples/
   cat examples/basic_usage.go
   ```

4. **开始开发**：
   - 基于 `pkg/chain/` 扩展新功能
   - 基于 `pkg/events/` 实现新的监听器
   - 参考示例代码快速开发

## 💡 实用技巧

### 1. 查看交易详情
```bash
# 在Solana Explorer中查看
https://explorer.solana.com/tx/<SIGNATURE>?cluster=devnet
```

### 2. 监控账户活动
```bash
# 使用Solscan
https://solscan.io/account/<ADDRESS>?cluster=devnet
```

### 3. 获取更多测试SOL
```bash
# 方法1: 使用CLI
solana airdrop 2 <address> --url devnet

# 方法2: 使用Web水龙头
https://faucet.solana.com/
```

### 4. 调试技巧
```bash
# 查看详细日志
RUST_LOG=debug ./bin/event_listener

# 使用Go调试
dlv debug cmd/block_query/main.go
```

## 🎓 学习资源

- **官方文档**: https://docs.solana.com/
- **Go SDK文档**: https://pkg.go.dev/github.com/gagliardetto/solana-go
- **Solana Cookbook**: https://solanacookbook.com/
- **示例代码**: 查看 `examples/` 目录

---

**准备好了吗？** 运行你的第一个示例：

```bash
make run-examples
```

祝你学习愉快！🎉
