# 修复前故障复现（Docker）

## 项目与标准命令

项目：Trail Beacon Orchestrator。

## 环境构建与编译

Docker 镜像构建和容器内 `go build ./...` 均通过；当前平台为 linux/arm64。

## 故障触发步骤

运行以下定向测试，使用已经取消的信号请求并观察节点状态和历史：

```bash
go test ./internal/service -run TestCanceledSignalRequestDoesNotMutateState -count=1
```

## 实际错误输出

```text
--- FAIL: TestCanceledSignalRequestDoesNotMutateState (0.00s)
    canceled_signal_test.go:24: canceled request unexpectedly succeeded
FAIL
FAIL	example.com/trailbeacon/internal/service	0.001s
```

## 期望行为

请求生命周期已经结束后，请求应返回取消错误，节点状态和信号历史都不应被写入；仍然有效的在线请求应继续成功。
