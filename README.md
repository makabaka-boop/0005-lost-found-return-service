# 失物招领与归还服务

面向校园与社区的失物招领后端服务，实现「登记 — 检索 — 认领 — 核验 — 归还」完整闭环，
普通用户发布寻物/招领信息，管理员审核可疑信息并核验认领，所有状态变更写入流水保证可追溯。
已包含举报审核、失物—招领匹配、超期自动关闭、站内通知与统计报表等扩展能力。

## 快速开始

依赖 PostgreSQL，连接参数由 `DATABASE_URL` 环境变量配置：

```bash
export DATABASE_URL="postgres://user:pass@localhost:5432/lostfound?sslmode=disable"
go run ./cmd/server
```

服务唯一监听 `:8080`（可用 `ADDR` 覆盖），启动时自动执行建表迁移并建索引。

## 健康检查

```bash
curl http://localhost:8080/healthz
# {"status":"ok"}
```

## 核心 API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET  | `/healthz` | 健康检查 |
| POST | `/api/v1/items` | 发布物品（LOST/FOUND） |
| GET  | `/api/v1/items` | 列表检索（支持 type/category/status/keyword/location/from/to/page/page_size） |
| GET  | `/api/v1/items/{id}` | 物品详情 |
| POST | `/api/v1/items/{id}/claims` | 提交认领申请 |
| POST | `/api/v1/claims/{id}/verify` | 管理员核验认领 |
| POST | `/api/v1/items/{id}/return` | 归还完成 |
| POST | `/api/v1/items/{id}/close` | 管理员关闭记录 |
| GET  | `/api/v1/items/{id}/status-logs` | 查询变更流水 |
| POST | `/api/v1/items/{id}/flags` | 举报可疑物品 |
| GET  | `/api/v1/items/{id}/matches` | 失物—招领匹配建议 |
| GET  | `/api/v1/notifications` | 拉取站内通知 |
| POST | `/api/v1/notifications/read-all` | 标记全部已读 |
| GET  | `/api/v1/admin/flags` | 管理员待审核举报队列 |
| POST | `/api/v1/admin/flags/{id}/review` | 管理员审核举报 |
| POST | `/api/v1/admin/flags/review-batch` | 管理员批量审核举报 |
| GET  | `/api/v1/admin/stats?dimension=category\|status\|date` | 统计报表 |

管理员接口需要通过请求头 `X-User-Role: ADMIN` 标识身份；默认视为普通用户（`X-User-Role: USER`）。

## 后台任务

服务启动后周期性关闭超期未处理记录（operator 记为 system 并写流水）。调度间隔与超期阈值由环境变量配置：

```bash
export SCHEDULER_INTERVAL="1h"     # 默认 1 小时
export SCHEDULER_OVERDUE="720h"    # 默认 30 天超期
```

## 状态机

```
PENDING ──认领──▶ MATCHED ──核验通过──▶ VERIFIED ──归还──▶ RETURNED
   │                  │                    │
   └──────────────CLOSED（管理员关闭）───────┘
```

非法流转返回 409，每次变更在同一事务内追加写入 `status_change_logs`。

## 测试

```bash
go test -count=1 ./...
```

单元测试覆盖字段校验、状态机、错误语义与匹配打分/统计维度校验；状态流转与流水落库的集成测试需要 `TEST_DATABASE_URL` 环境变量指向一个可用的测试库。

## 冒烟测试

```bash
scripts/smoke_test.sh
```

脚本会真实启动服务、请求健康检查并确认 200 成功响应，最后用 trap 清理进程与临时数据。

## 构建镜像

```bash
docker build -t lostfound .
# 多架构：docker buildx build --platform linux/arm64,linux/amd64 -t lostfound .
```

## 部署

```bash
docker compose up -d
```

Dockerfile 采用多阶段构建，同时兼容 linux/arm64 与 linux/amd64，EXPOSE 8080。
