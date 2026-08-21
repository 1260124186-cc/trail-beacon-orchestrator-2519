# Bug 复现说明

## 项目与标准命令

项目：Trail Beacon Orchestrator。以下命令在项目根目录执行。

## 环境构建与编译

```bash
go test -race ./internal/service -run TestConcurrentSignalIngestion -count=1
```

## 故障触发步骤

并行向同一信标提交多个有效信号。

## 实际错误输出

go test -race 报告 data race，测试失败。

## 期望行为

并发有效信号安全完成，状态和历史保持一致。
