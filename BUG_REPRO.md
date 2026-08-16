# 修复前故障复现（Docker）

## 项目与标准命令
Community Garden Plot Service 是一个用于登记社区花园成员、地块预约和按日期统计使用情况的 Go HTTP 服务。在仓库根目录可使用以下标准命令：

```bash
go build ./...
go run ./cmd/garden-server
go test ./...
```

## 环境构建与编译
已在两个平台完成镜像构建和容器内编译：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t garden-plot-service-20260816-bug-004-base:amd64 .
docker run --rm --platform linux/amd64 garden-plot-service-20260816-bug-004-base:amd64 go build ./...
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t garden-plot-service-20260816-bug-004-base:arm64 .
docker run --rm --platform linux/arm64 garden-plot-service-20260816-bug-004-base:arm64 go build ./...
```

两个平台的镜像构建和容器内 `go build ./...` 均成功。故障在下节的测试命令中稳定触发。

## 故障触发步骤
在仓库根目录先构建 linux/amd64 镜像，再在容器内运行完整测试：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t garden-plot-service-20260816-bug-004-base:verify .
docker run --rm --platform linux/amd64 garden-plot-service-20260816-bug-004-base:verify go test ./...
```

## 实际错误输出
```text
?   	github.com/1260124186-cc/garden-plot-service-20260816/cmd/garden-server	[no test files]
?   	github.com/1260124186-cc/garden-plot-service-20260816/internal/domain	[no test files]
--- FAIL: TestCanceledUsageQueryStopsBeforeGeneratingAReport (0.00s)
    usage_cancellation_test.go:18: expected canceled request to stop the report, got <nil>
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/service	0.104s
--- FAIL: TestCanceledBookingQueryStopsBeforeReadingData (0.00s)
    booking_query_cancellation_test.go:17: expected canceled context error, got <nil>
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/store	0.138s
ok  	github.com/1260124186-cc/garden-plot-service-20260816/internal/transport	0.088s
FAIL
```

## 期望行为
当管理员取消使用率查询、页面关闭或请求超时时，同一查询应停止并向调用方返回取消结果，而不是继续生成并返回成功的使用率统计。
