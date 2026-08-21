# trail-beacon-orchestrator__003 Docker 交付说明

## 项目概览
- Trail Beacon Orchestrator 是一个面向山地巡护团队的 Go HTTP 服务，用于登记路线信标、接收心跳读数、生成路线状态快照并记录现场维护备注。它使用内存存储，适合本地演示和离线测试。
- Go module: `example.com/trailbeacon`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/trailbeacon
```

## Docker 构建

```bash
./build_benzhi_docker.sh trail-beacon-orchestrator__003-benzhi linux/amd64
docker run --rm -it trail-beacon-orchestrator__003-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `20`, `35`, `80`, `139`, `18080`
