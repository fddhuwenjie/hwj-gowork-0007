# 航标蓄电池更换记录服务

本服务用于管理航标、电池批次、安装更换记录，并支持查询即将到期的在用电池。服务使用标准库 HTTP JSON 接口，数据存储于内存中，适合演示与测试。

## 功能特性

- 航标登记
- 电池批次登记
- 电池报废标记
- 安装电池（自动结束旧安装记录，保证每航标同一时刻仅一块在用电池）
- 拆下电池并记录原因
- 查询即将到期的在用电池（基于可注入时钟）

## 目录结构

```
.
├── cmd/
│   └── beacon-battery-service/
│       └── main.go          # 服务入口
├── internal/
│   ├── domain/              # 领域模型与错误
│   ├── clock/               # 时钟接口
│   ├── store/               # 内存存储实现
│   ├── service/             # 业务逻辑
│   └── httpapi/             # HTTP 处理器与路由
├── docs/                    # 接口文档与部署说明
├── go.mod
└── README.md
```

## 快速开始

### 本地运行

```bash
go run ./cmd/beacon-battery-service
```

服务默认监听 `:8080`。

### 运行测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 环境要求

- Go 1.21 及以上（推荐 1.26.5）
- GOTOOLCHAIN=local

## 接口文档

详见 [docs/api.md](docs/api.md)。

## 部署说明

支持 Docker 容器部署，详见 [docs/deployment.md](docs/deployment.md)。
