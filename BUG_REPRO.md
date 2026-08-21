# Bug 复现说明

## 项目与标准命令

项目：Trail Beacon Orchestrator。以下命令在项目根目录执行。

## 环境构建与编译

```bash
go test ./internal/httpapi -run TestSnapshotBeforeFirstSignal -count=1
```

## 故障触发步骤

登记一个未接收信号的节点后读取路线快照。

## 实际错误输出

panic: runtime error: invalid memory address or nil pointer dereference。

## 期望行为

快照正常返回新节点信息，不发生 panic。
