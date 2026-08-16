# 修复前故障复现（Docker）

## 项目与标准命令

本项目为社区花园管理员提供成员登记、地块工时预约、签到/取消和按日期统计使用率的 HTTP 服务。在仓库根目录可执行以下标准命令：

```bash
go build ./...
go run ./cmd/garden-server
go test ./...
```

## 环境构建与编译

已实际执行以下 linux/amd64 命令，镜像构建和容器内 `go build ./...` 均成功：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t garden-plot-service:delivery-base-amd64 .
docker run --rm --platform linux/amd64 garden-plot-service:delivery-base-amd64 go build ./...
```

已实际执行以下 linux/arm64 命令，镜像构建和容器内 `go build ./...` 均成功：

```bash
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t garden-plot-service:delivery-base-arm64 .
docker run --rm --platform linux/arm64 garden-plot-service:delivery-base-arm64 go build ./...
```

## 故障触发步骤

在仓库根目录先构建 linux/amd64 镜像，再执行以下命令：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t garden-plot-service:delivery-base-amd64 .
docker run --rm --platform linux/amd64 garden-plot-service:delivery-base-amd64 go test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/garden-plot-service-20260816/cmd/garden-server	[no test files]
?   	github.com/1260124186-cc/garden-plot-service-20260816/internal/domain	[no test files]
--- FAIL: TestReservationLifecycleAndCapacity (0.00s)
    booking_service_test.go:33: expected capacity error, got <nil>
--- FAIL: TestReservationCountsEveryExistingBookingBeforeCheckingCapacity (0.00s)
    reservation_capacity_test.go:33: expected full plot to reject another reservation, got <nil>
--- FAIL: TestUsageReportIncludesEveryBookingInTheDateRange (0.01s)
    usage_completeness_test.go:37: expected both bookings in the report, got {From:2026-08-18 00:00:00 +0000 UTC To:2026-08-18 00:00:00 +0000 UTC Scheduled:1 CheckedIn:0 Canceled:0 ReservedHours:2}
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/service	0.094s
?   	github.com/1260124186-cc/garden-plot-service-20260816/internal/store	[no test files]
ok  	github.com/1260124186-cc/garden-plot-service-20260816/internal/transport	0.120s
FAIL

exit_status=1
```

## 期望行为

同一天同一地块已经达到可预约工时上限时，新的预约请求应被拒绝；取消后的预约应继续按既有规则释放可用工时。按日期查询使用率时，应统计该范围内所有有效预约的数量和工时。
