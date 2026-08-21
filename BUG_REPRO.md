# Bug 复现说明

## 项目与标准命令

项目：Trail Beacon Orchestrator。以下命令在项目根目录执行。

## 环境构建与编译

```bash
go test ./internal/service -run TestSilencedBeaconRejectDoesNotChangeState -count=1
```

## 故障触发步骤

先静默节点，再提交一条信号。

## 实际错误输出

TestSilencedBeaconRejectDoesNotChangeState: status=active。

## 期望行为

静默节点保持静默且不保留被拒绝信号。
