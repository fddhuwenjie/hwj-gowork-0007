# 部署说明

服务可运行在本地环境或 Docker 容器中。

## 本地运行

```bash
# 构建
go build ./cmd/beacon-battery-service

# 运行
./beacon-battery-service
```

默认监听 `:8080`。可通过环境变量 `PORT` 修改（当前版本未实现，可自行扩展）。

## Docker 部署

仓库已包含 Dockerfile 和构建脚本，支持 linux/amd64 与 linux/arm64 架构。

### 构建镜像

```bash
./build_docker.sh   # 构建 linux/amd64 镜像
./build_benzhi_docker.sh  # 构建 linux/arm64 镜像（或根据脚本内容）
```

### 运行容器

```bash
docker run -p 8080:8080 <镜像名>
```

### 无网络离线运行

镜像内已包含可执行文件，不依赖外部服务，可在离线环境中正常启动。

## 测试与验证

在项目根目录执行：

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

全部通过即可。
