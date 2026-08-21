# 修复前故障复现（Docker）

## 项目与标准命令

项目：Trail Beacon Orchestrator。

## 环境构建与编译

Docker 镜像构建和容器内 `go build ./...` 均通过；当前平台为 linux/arm64。

## 故障触发步骤

运行以下定向测试，先成功登记一个信标，再重复提交相同登记请求：

```bash
go test ./internal/httpapi -run TestDuplicateBeaconRegistrationReturnsConflict -count=1
```

## 实际错误输出

```text
--- FAIL: TestDuplicateBeaconRegistrationReturnsConflict (0.00s)
    duplicate_beacon_test.go:27: duplicate status=400 body={"error":"register beacon: create beacon duplicate-beacon: beacon already exists"}
FAIL
FAIL	example.com/trailbeacon/internal/httpapi	0.002s
```

## 期望行为

首次登记保持成功；重复登记应返回表示资源冲突的 HTTP 响应，而不是普通参数错误。
