# 修复前故障复现（Docker）

## 项目与标准命令

项目：Trail Beacon Orchestrator。

## 环境构建与编译

Docker 镜像构建和容器内 `go build ./...` 均通过；当前平台为 linux/arm64。

## 故障触发步骤

运行以下定向测试，先提交时间较新的信号，再提交时间较早但有效的补传信号：

```bash
go test ./internal/service -run TestLateSignalDoesNotMoveCurrentStateBackward -count=1
```

## 实际错误输出

```text
--- FAIL: TestLateSignalDoesNotMoveCurrentStateBackward (0.00s)
    out_of_order_signal_test.go:30: last signal moved backward: 2026-08-21 00:02:00 +0000 UTC
FAIL
FAIL	example.com/trailbeacon/internal/service	0.001s
```

## 期望行为

较早到达的有效补传记录可以保留在历史中，但节点当前状态的最近信号时间和电量不应回退。
