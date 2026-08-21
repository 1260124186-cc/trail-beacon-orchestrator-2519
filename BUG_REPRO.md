# 修复前故障复现（Docker）

## 项目与标准命令

项目：Trail Beacon Orchestrator。

## 环境构建与编译

Docker 镜像构建和容器内 `go build ./...` 均通过；当前平台为 linux/arm64。

## 故障触发步骤

运行以下定向测试，按到达顺序写入三条时间不同的信号，调用最近信号查询后再次读取历史：

```bash
go test ./internal/service -run TestSignalHistoryKeepsArrivalOrderAfterLatestLookup -count=1
```

## 实际错误输出

```text
--- FAIL: TestSignalHistoryKeepsArrivalOrderAfterLatestLookup (0.00s)
    signal_history_test.go:35: arrival order changed at 1: got 2026-08-21 00:02:00 +0000 UTC want 2026-08-21 00:01:00 +0000 UTC
FAIL
FAIL	example.com/trailbeacon/internal/service	0.001s
```

## 期望行为

最近信号查询应返回最新信号，但不应改变后续历史读取看到的到达顺序。
