# Trail Beacon Orchestrator

Trail Beacon Orchestrator 是一个面向山地巡护团队的 Go HTTP 服务，用于登记路线信标、接收心跳读数、生成路线状态快照并记录现场维护备注。它使用内存存储，适合本地演示和离线测试。

## 目录结构
- `cmd/trailbeacon`：HTTP 服务入口。
- `internal/domain`：信标、信号、快照和维护记录模型。
- `internal/store`：线程安全的内存数据存储。
- `internal/normalize`、`internal/validation`：输入规范化与规则校验。
- `internal/aggregation`：路线快照和风险等级聚合。
- `internal/service`：登记、信号、快照和维护业务流程。
- `internal/httpapi`：HTTP 路由、请求解析和响应编码。
- `internal/config`、`internal/runtime`：运行配置和服务启动编排。

## 运行
```bash
go run ./cmd/trailbeacon
go build ./...
go test ./...
```
默认监听 `:18080`，可用 `TRAIL_BEACON_ADDR` 修改。

## API
- `GET /healthz`：健康检查。
- `GET /v1/info`：服务信息。
- `POST /v1/beacons`：登记信标，输入 `id`、`route`、`latitude`、`longitude`。
- `POST /v1/beacons/{id}/signals`：接收 `recorded_at`、`battery`、`temperature`。
- `GET /v1/routes/{route}/snapshot`：查看路线节点和风险计数。
- `POST /v1/beacons/{id}/maintenance`：记录 `note` 与 `operator`。

服务只依赖标准库；数据保存在进程内，重启后清空。
