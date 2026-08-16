# 社区花园地块预约服务 Docker 说明

本项目为社区花园管理员提供成员登记、地块工时预约、签到/取消和使用率统计能力。服务使用进程内存保存演示数据，不依赖外部数据库或网络服务。

在仓库根目录可直接执行：

```bash
go build ./...
go run ./cmd/garden-server
go test ./...
```

服务启动后监听 `8080` 端口。健康检查为 `GET /health`；可用以下真实业务请求登记成员：

```bash
curl -X POST http://localhost:8080/members \
  -H 'Content-Type: application/json' \
  -d '{"id":"m-1","name":"Lin"}'
```

## 版本与容器边界

`go.mod` 固定 Go 语言版本为 `1.26.2`，`benzhi.Dockerfile` 使用同版本 Go 工具链，并通过 `GOTOOLCHAIN=local` 禁止容器在构建时自动切换工具链。镜像始终从仓库源码编译：先执行 `go mod download`，再执行 `go build ./...`；不复制宿主机二进制文件。

## 双架构标准验收

以下两条命令分别验证 `linux/amd64` 和 `linux/arm64`。脚本实际会构建对应镜像、启动服务容器、在容器中执行 `go build ./...`、轮询健康检查，并提交一次成员登记 API 请求：

```bash
./build_benzhi_docker.sh linux/amd64
./build_benzhi_docker.sh linux/arm64
```

也可以手工执行：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t garden-plot-service:amd64 .
docker run -d --name garden-plot-service -p 8080:8080 garden-plot-service:amd64
docker exec garden-plot-service go build ./...
curl http://localhost:8080/health
curl -X POST http://localhost:8080/members -H 'Content-Type: application/json' -d '{"id":"m-1","name":"Lin"}'
docker rm -f garden-plot-service
```

将手工构建命令中的 `linux/amd64` 和镜像名替换为 `linux/arm64` 即可完成另一架构的同等验证。

通过标准是：镜像构建、容器内 `go build ./...` 和服务启动均返回退出码 0；健康检查返回 `{"status":"ok"}`；成员登记请求返回 HTTP 201。测试阶段使用 `go test ./...`，全部公开测试通过即表示本地业务回归通过。
