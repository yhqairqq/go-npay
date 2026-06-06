# go-npay

Java 项目 `npay-account` 的 Go 重写，基于 **Hertz + Kitex + Gorm + RocketMQ + netpoll + gopool**。

## 模块对照

| Java 模块 | Go 包 | 功能 |
|-----------|-------|------|
| npay-account-system | `internal/account` | 客户户/内部户、余额、流水、冻结、划转 |
| npay-core | `internal/pay` | 支付引擎、退款、渠道路由 |
| npay-cashier | `internal/cashier` | 收银台 H5、交易单、会话轮询 |
| npay-clearing-system | `internal/clearing` | 清算批次、结算单 |
| npay-accounting-center | `internal/accounting` | 规则引擎、凭证生命周期、缓冲刷盘、期间结账 |
| npay-profit-sharing | `internal/profitsharing` | waterfall 分润、规则校验、异步 MQ、挂账 |
| npay-ops-system | `internal/ops` | 商户、协议、合同、场景码 |
| npay-server | `cmd/server` | 统一 HTTP `/api` + Kitex RPC |

## 架构

```
cmd/server
  ├── Hertz /api (:8080, netpoll)
  ├── Kitex NpayService (:8888, netpoll mux)
  ├── RocketMQ producer/consumer (SPLIT_EXECUTE, POSTING_FLUSH)
  └── gopool worker pool
         │
         ├── account → event bus → accounting
         ├── pay → split hook → profitsharing (sync / async MQ)
         └── Gorm → MySQL (npay)
```

## 快速开始

### 1. 初始化数据库

```bash
make init-npay
```

### 2. 生成 Kitex 代码（如 idl 有变更）

```bash
make kitex-gen
```

### 3. 启动服务

```bash
make server
```

- HTTP: `http://localhost:8080/api`
- Kitex RPC: `:8888`
- 收银台 H5: `http://localhost:8080/api/cashier/index.html?token=<sessionToken>`

### 4. 冒烟测试

```bash
chmod +x scripts/smoke.sh
./scripts/smoke.sh
```

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `MYSQL_DSN` | `root:yhq123@tcp(192.168.0.107:3306)/npay?...` | MySQL |
| `HTTP_ADDR` | `:8080` | Hertz 监听地址 |
| `RPC_ADDR` | `:8888` | Kitex NpayService |
| `USER_RPC_ADDR` | `:8889` | Kitex UserService（demo） |
| `USER_DEMO_ENABLED` | `true` | 启用 User demo HTTP/RPC |
| `ROCKETMQ_NAMESERVER` | `192.168.0.107:9876` | NameServer |
| `ROCKETMQ_TOPIC` | `TestTopic` | Topic |
| `MQ_ENABLED` | `true` | 是否启用 MQ |
| `SPLIT_ASYNC` | `false` | 支付成功后异步分账 |
| `BUFFER_FLUSH_INTERVAL` | `5m` | 记账缓冲定时刷盘 |
| `WORKER_POOL_CAP` | `1000` | gopool 容量 |

## 演示账户（seed）

| 角色 | accountId | accountNo |
|------|-----------|-----------|
| 平台内部户 | 1 | ACC_PLATFORM_01 |
| 商户 | 2 | ACC_MERCHANT_01 |
| 用户（余额 10000） | 3 | ACC_USER_01 |

## 主要 API 概览

- **账户**: `/api/account/customer/*`, `/api/account/internal/*`
- **支付/退款**: `/api/pay/*`
- **收银台**: `/api/cashier/*`
- **清结算**: `/api/clearing/*`
- **会计**: `/api/accounting/*`（凭证、规则引擎、期间、总账、审计）
- **分润**: `/api/profit-sharing/*`（preview/execute/reverse/规则集 CRUD）
- **运营**: `/api/ops/*`
- **演示**: `/api/demo/*`（Seata AT、XTS TCC、MQ 发送、User CRUD）
- **渠道通知**: `POST /api/channel/notify/:channelCode`

## 目录结构

```
cmd/server/           # 主入口（Hertz + Kitex + MQ）
cmd/init_npay/        # 数据库初始化
idl/npay.thrift       # Kitex 分润/支付 RPC
internal/
  account/            # 账户
  pay/                # 支付 + 渠道
  cashier/            # 收银台
  clearing/           # 清结算
  accounting/         # 会计中心
  profitsharing/      # 分润引擎
  ops/                # 运营
  mq/                 # MQ 消费分发
  server/             # HTTP 路由与 Handler
pkg/mq/               # RocketMQ 封装
pkg/pool/             # gopool 封装
sql/                  # schema + seed
scripts/smoke.sh      # 冒烟脚本
```

## 与 Java 版差异

- 核心链路已对齐：动账 → 事件记账、支付状态机、分润 waterfall、凭证 lifecycle、MQ 异步分账。
- **`cmd/server` 为唯一主入口**（Hertz + Npay/User Kitex + MQ）；`cmd/rpc`、`cmd/http` 已废弃。
- 部分运营/合同能力为精简实现，可按 `internal/ops` 继续扩展。
