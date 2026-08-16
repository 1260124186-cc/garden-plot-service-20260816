# 修复前故障复现（Docker）

## 项目与标准命令

本项目为社区花园管理员提供成员登记、地块工时预约、签到/取消和使用率统计服务，数据保存在进程内存中。在仓库根目录可执行：

```bash
go build ./...
go run ./cmd/garden-server
go test ./...
```

## 环境构建与编译

已实际完成以下两个平台的镜像构建和容器内编译，两个平台的镜像构建与 `go build ./...` 均成功：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t garden-plot-service-verify-bug-001:base .
docker run --rm --platform linux/amd64 garden-plot-service-verify-bug-001:base go build ./...
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t garden-plot-service:bug-001-base-arm64 .
docker run --rm --platform linux/arm64 garden-plot-service:bug-001-base-arm64 go build ./...
```

## 故障触发步骤

在仓库根目录先按上节构建 `linux/amd64` 基线镜像，再执行：

```bash
docker run --rm --platform linux/amd64 garden-plot-service-verify-bug-001:base sh -c 'GOTOOLCHAIN=local go test ./...'
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/garden-plot-service-20260816/cmd/garden-server	[no test files]
?   	github.com/1260124186-cc/garden-plot-service-20260816/internal/domain	[no test files]
--- FAIL: TestReservationForMissingPlotReturnsNotFoundInsteadOfPanicking (0.00s)
    reservation_absence_test.go:23: missing plot must not panic: runtime error: invalid memory address or nil pointer dereference
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/service	0.045s
--- FAIL: TestMissingPlotIsNotReportedAsPresent (0.00s)
    plot_lookup_contract_test.go:16: missing plot must not be reported as present
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/store	0.043s
ok  	github.com/1260124186-cc/garden-plot-service-20260816/internal/transport	0.059s
FAIL
```

## 期望行为

当已登记成员提交不存在或已删除的地块编号时，预约请求应返回可处理的未找到结果，不应创建预约，也不应让服务异常中断。已有地块的容量校验和正常预约流程应继续保持可用。
