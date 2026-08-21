# 修复前故障复现（Docker）

## 项目与标准命令

项目：Trail Beacon Orchestrator。

## 环境构建与编译

Docker 镜像构建和容器内 `go build ./...` 均通过；当前平台为 linux/arm64。

## 故障触发步骤

运行以下定向测试，提交一条会被校验拒绝的信号，再检查历史统计：

```bash
go test ./internal/service -run TestRejectedSignalIsNotAddedToHistory -count=1
```

## 实际错误输出

```text
--- FAIL: TestRejectedSignalIsNotAddedToHistory (0.00s)
    rejected_signal_history_test.go:25: rejected signal recorded: 1
FAIL
FAIL	example.com/trailbeacon/internal/service	0.001s
```

## 期望行为

被拒绝的信号不应出现在历史中；有效信号仍应正常进入历史。
