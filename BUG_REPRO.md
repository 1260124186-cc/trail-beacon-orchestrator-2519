# Bug 复现说明

## 项目与标准命令

项目：Trail Beacon Orchestrator。以下命令在项目根目录执行。

## 环境构建与编译

```bash
go test ./internal/httpapi -run TestExpiredSignalIsRejectedAtHTTPBoundary -count=1
```

## 故障触发步骤

提交一条超过 24 小时的旧信号。

## 实际错误输出

expired signal status = 202, body 中 accepted=true。

## 期望行为

过期信号返回 400，不更新节点。
