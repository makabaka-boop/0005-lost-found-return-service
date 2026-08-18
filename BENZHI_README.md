# 失物招领与归还服务 (评测打包说明)

面向校园与社区的失物招领后端服务，实现「登记 — 检索 — 认领 — 核验 — 归还」完整闭环，
普通用户发布寻物/招领信息，管理员审核可疑信息并核验认领，所有状态变更写入流水保证可追溯。
已包含举报审核、失物—招领匹配、超期自动关闭、站内通知与统计报表等扩展能力。

本目录为纯 Go 项目（无独立前端工程），依赖 PostgreSQL，连接参数由 `DATABASE_URL` 环境变量配置。

## 标准命令

```bash
go build ./...              # 编译（构建镜像时已执行一次）
go run ./cmd/server        # 启动（需先配置 DATABASE_URL 指向可用 PostgreSQL）
go test ./...              # 测试（单元测试无需外部依赖；集成测试需 TEST_DATABASE_URL）
go version                 # 查看 Go 工具链版本
```

## 运行说明

服务唯一监听 `:8080`（可用 `ADDR` 覆盖），启动时自动执行建表迁移并建索引。
运行前需准备 PostgreSQL，并设置连接串，例如：

```bash
export DATABASE_URL="postgres://user:pass@localhost:5432/lostfound?sslmode=disable"
go run ./cmd/server
```

健康检查：

```bash
curl http://localhost:8080/healthz
# {"status":"ok"}
```

冒烟测试（真实启动服务并请求健康检查）：

```bash
scripts/smoke_test.sh
```

## 镜像构建与验证

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/amd64   # x86 平台
./build_benzhi_docker.sh my-go-task linux/arm64   # Apple M 系列
docker run -it my-go-task:latest                  # 启动容器，进入 bash
```

进入容器后可直接执行 `go build ./...`、`go test ./...` 等命令，Go 工具链与依赖已预置，
离线环境下无需再下载依赖。
