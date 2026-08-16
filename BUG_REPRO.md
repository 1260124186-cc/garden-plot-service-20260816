# 修复前故障复现（Docker）

## 项目与标准命令

本项目为社区花园管理员提供成员登记、地块工时预约、签到/取消和使用率统计能力，使用进程内存保存演示数据。在仓库根目录可执行：

```bash
go build ./...
go run ./cmd/garden-server
go test ./...
```

## 环境构建与编译

以下命令分别构建 linux/amd64 与 linux/arm64 镜像，并在容器内执行编译：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t garden-plot-service:amd64 .
docker run --rm --platform linux/amd64 garden-plot-service:amd64 go build ./...
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t garden-plot-service:arm64 .
docker run --rm --platform linux/arm64 garden-plot-service:arm64 go build ./...
```

两个平台的镜像构建和容器内 `go build ./...` 均成功；目标故障在下节的测试命令中触发。

## 故障触发步骤

在修复前的基线镜像中执行：

```bash
docker run --rm --platform linux/amd64 garden-plot-service:delivery-003-base-amd64 go test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/garden-plot-service-20260816/cmd/garden-server	[no test files]
?   	github.com/1260124186-cc/garden-plot-service-20260816/internal/domain	[no test files]
--- FAIL: TestCheckInReturnsStorageUpdateFailure (0.00s)
    checkin_persistence_test.go:47: expected storage error, got <nil>
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/service	0.105s
?   	github.com/1260124186-cc/garden-plot-service-20260816/internal/store	[no test files]
--- FAIL: TestCheckInReportsStorageFailureAsServerError (0.02s)
    checkin_response_test.go:44: expected 500 when check-in cannot be saved, got 200: {"id":"booking-001","member_id":"m-1","plot_id":"plot-1","date":"2026-08-18T00:00:00Z","hours":2,"status":"checked_in"}
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/transport	0.099s
FAIL
exit_status=1
```

## 期望行为

当签到保存失败时，调用方应收到服务失败结果，接口不得返回已签到的成功响应；普通输入校验仍应返回可处理的客户端提示。
