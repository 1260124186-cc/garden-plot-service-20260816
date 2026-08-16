# 修复前故障复现（Docker）

## 项目与标准命令

社区花园地块预约服务用于登记成员和地块、管理预约签到与取消，并提供使用率统计。仓库根目录可执行以下标准命令：

```bash
go build ./...
go run ./cmd/garden-server
go test ./...
```

## 环境构建与编译

修复前的 Docker 镜像可在两个平台构建，容器内 `go build ./...` 均可成功执行。实际使用的构建与容器内编译命令如下：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t garden-plot-service:amd64 .
docker run -d --name garden-plot-service -p 8080:8080 garden-plot-service:amd64
docker exec garden-plot-service go build ./...
docker rm -f garden-plot-service

docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t garden-plot-service:arm64 .
docker run -d --name garden-plot-service -p 8080:8080 garden-plot-service:arm64
docker exec garden-plot-service go build ./...
docker rm -f garden-plot-service
```

## 故障触发步骤

在仓库根目录以修复前源码构建 Docker 镜像后，执行以下命令：

```bash
docker run --rm --platform linux/amd64 garden-plot-service:delivery-bug005-base go test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/garden-plot-service-20260816/cmd/garden-server	[no test files]
?   	github.com/1260124186-cc/garden-plot-service-20260816/internal/domain	[no test files]
--- FAIL: TestCancelReturnsThePersistedCanceledState (0.00s)
    cancellation_state_test.go:36: expected canceled response state, got checked_in
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/service	0.204s
?   	github.com/1260124186-cc/garden-plot-service-20260816/internal/store	[no test files]
--- FAIL: TestCancelEndpointReturnsCompletedCancellation (0.02s)
    cancellation_response_test.go:39: expected completed cancellation response, got 202: {"status":"cancellation queued"}
FAIL
FAIL	github.com/1260124186-cc/garden-plot-service-20260816/internal/transport	0.193s
FAIL
```

## 期望行为

取消已签到预约时，同一请求应返回已经完成的取消状态，页面可据此确认预约已取消并可继续进行后续地块工时处理。若保存取消结果失败，接口应返回失败结果，而不能把该预约显示为已取消。
