# 失物招领与归还服务·项目文档

## 一、业务目标与真实使用者
面向校园与社区，帮助失主快速找回遗失物品、拾获者便捷发布招领信息，并让管理员对可疑信息与认领过程做可信核验，形成登记—检索—认领—核验—归还的完整闭环。真实使用者分三类：
1. 普通用户（失主或拾获者）：发布寻物/招领信息、检索物品、提交认领申请。
2. 管理员：审核可疑信息、核验认领申请、关闭无效记录、查阅变更流水。
3. 系统运维：通过 GET /healthz 与 scripts/smoke_test.sh 验证服务可用性。

## 二、核心业务闭环
1. 用户发布物品（LOST 寻物 / FOUND 招领），提交标题、类别、发生地点、发生时间、联系方式等必填字段。
2. 其他用户按关键字、类别、类型、地点、状态、时间范围检索列表。
3. 潜在失主查看详情后提交认领申请，附认领描述与凭证。
4. 管理员核验认领申请，通过后物品进入已核验并最终已归还。
5. 管理员可关闭无效、重复或可疑记录。
6. 每次状态变更均追加写入流水，保证全程可追溯。

## 三、实体字段和关系
- users：id、phone、email、role（USER/ADMIN）、created_at、updated_at。
- items：id、type（LOST/FOUND）、title、category、location、occurred_at、contact、contact_type（PHONE/EMAIL）、description、status、publisher_id、created_at、updated_at。
- claims：id、item_id、claimant_id、description、proof、status（PENDING/APPROVED/REJECTED）、reviewed_by、reviewed_at、created_at。
- status_change_logs：id、item_id、from_status、to_status、operator_id、reason、created_at。
关系：items.publisher_id→users.id；claims.item_id→items.id；claims.claimant_id→users.id；claims.reviewed_by→users.id；status_change_logs.item_id→items.id、operator_id→users.id。

## 四、状态流转与约束
物品状态：PENDING 待认领、MATCHED 已匹配、VERIFIED 已核验、RETURNED 已归还、CLOSED 已关闭。
合法流转：PENDING→MATCHED（提交认领后匹配）；MATCHED→VERIFIED（管理员核验通过）；VERIFIED→RETURNED（归还完成）；PENDING/MATCHED/VERIFIED→CLOSED（管理员关闭）。非法流转返回 409。
字段约束：title 长度 1~200 字符；category 必须属于预设枚举；location 非空；occurred_at 不得晚于当前时间；contact 必须为合法手机号或邮箱（据此推断 contact_type）；type 仅允许 LOST/FOUND。

## 五、API 输入输出和错误语义
统一 JSON；错误统一返回 {code,message,field,details}。
- GET /healthz：200，返回 {status:"ok"}。
- POST /api/v1/items：入参 type、title、category、location、occurred_at、contact、description；201 返回物品完整结构；400 字段非法。
- GET /api/v1/items：query 支持 type、category、status、keyword、location、from、to、page、page_size；200 返回 {items,total,page,page_size}。
- GET /api/v1/items/{id}：200 返回详情；404 不存在。
- POST /api/v1/items/{id}/claims：入参 description、proof；201 返回认领记录；404 物品不存在；409 物品已关闭或已归还。
- POST /api/v1/claims/{id}/verify：管理员；入参 approved、reason；200 返回更新后的物品与认领；403 非管理员；409 认领已处理。
- POST /api/v1/items/{id}/close：管理员；入参 reason；200；409 已关闭。
- GET /api/v1/items/{id}/status-logs：200 返回流水数组；404 物品不存在。
错误语义：400 校验失败（field 定位）、401 未认证、403 权限不足、404 资源不存在、409 状态冲突、422 业务规则失败、500 内部错误，均返回上述 JSON 结构。

## 六、持久化与变更留存
PostgreSQL 持久化，启动时执行迁移建表并建索引（item 的 type/category/status、occurred_at、location）。status_change_logs 只追加、不修改、不删除；服务层在每次状态迁移时与业务更新在同一事务内写入流水，保证一致性。连接参数由 DATABASE_URL 环境变量配置。

## 七、模块边界
分层：handler（HTTP 入出参）→ service（业务规则、校验、状态机）→ repository（SQL/事务）；model 定义实体与枚举；config 加载配置；server 组装路由与中间件。初始核心版本约 18~24 个生产 .go 文件、约 1600~2200 行有效代码，全部代码均被启动路径、API 路由或业务服务真实调用，禁止空实现、无调用模块、无意义包装与其他死代码。

## 八、关键测试
测试代码不计入规模，需覆盖：
1. 字段校验：标题/类别/地点/时间/联系方式非法场景全部返回 400。
2. 状态流转：合法迁移成功、非法迁移 409、并发迁移不产生脏流水。
3. 流水落库：每次变更产生唯一递增流水，事务回滚无残留。
4. 错误语义：400/401/403/404/409/422 映射正确。

## 九、启动冒烟和验收场景
scripts/smoke_test.sh 真实启动服务监听 8080，请求 GET /healthz 确认 200 成功响应，并用 trap 清理进程与临时数据。
验收场景：
1. 发布寻物与招领各一条，字段校验生效。
2. 列表检索命中、详情可查。
3. 提交认领申请，物品状态变 MATCHED。
4. 管理员核验通过，状态 VERIFIED。
5. 归还完成，状态 RETURNED。
6. 查询流水，确认至少 3 条变更记录。
7. 对已归还记录再次关闭返回 409。
验收过程计划记录并跟踪 5 条 Bug 数据，纳入缺陷清单。

## 十、构建与部署
提供独立 Dockerfile，多阶段构建，同时支持 linux/arm64 与 linux/amd64，EXPOSE 8080，服务唯一监听 8080；使用 docker buildx 产出多架构镜像。

## 十一、两阶段实施计划
### 初始核心版本（目标约 1600~2200 行、18~24 个生产 .go 文件）
完整可运行最小闭环：认证、物品发布、列表检索、详情、认领申请、核验、关闭、流水查询、健康检查、PostgreSQL 迁移与变更流水。模块：cmd/server、config、server、middleware、handler（health/item/claim/status_log）、service（item/claim/validator）、repository（db/item/claim/status_log）、model（user/item/claim/status_log/errors）、httpx（response/request/error）。禁止复制粘贴、空实现、无调用包装。

### 第一次业务扩写（目标约 2600~3800 行、28~40 个生产 .go 文件）
初始版本稳定后新增真实业务能力，不靠一句话需求加行数指标凑代码：
1. 举报与审核队列：用户举报可疑物品，管理员批量审核并标记处理结果。
2. 失物—招领匹配建议：按类别、地点、时间窗口返回候选匹配列表。
3. 后台任务：定时自动关闭超期未处理记录，operator 记为 system 并写流水。
4. 站内通知：状态变更生成通知记录并支持 API 拉取。
5. 统计报表：按类别/状态/日期返回汇总数据。
新增 report/flag、matching、scheduler、notification、stats 等模块，全部通过 API、后台任务或启动路径被真实调用。扩写后最终规模满足非测试 Go 源码严格大于 2000 且小于 5000 行、非测试 .go 文件严格大于 20 且小于 50 个；仅统计非测试生产 .go 文件有效代码，前端/测试/vendor/空行/纯注释均不计入。

代码质量与规模约束：不得用重复代码、死代码、空实现、无调用模块或无意义包装凑行数；每个生产文件、类型和函数都必须服务于文档中的真实业务路径，并由 API、业务服务、后台任务或启动流程实际使用。

## 十二、实现状态

### 初始核心版本 —— 已完成
认证、物品发布/列表/详情、认领申请、核验、关闭、归还、流水查询、健康检查、PostgreSQL 迁移与索引均可用。

### 第一次业务扩写 —— 已完成
1. 举报与审核队列：`POST /api/v1/items/{id}/flags` 提交举报；管理员 `GET /api/v1/admin/flags`、`POST /api/v1/admin/flags/{id}/review`、`POST /api/v1/admin/flags/review-batch` 批量审核并标记处理结果。
2. 失物—招领匹配建议：`GET /api/v1/items/{id}/matches` 按类别、地点、时间窗口返回候选及相似度得分。
3. 后台任务：`service/scheduler.go` 与 `scheduler_runner.go` 定时自动关闭超期记录，operator 记为 system（id=0）并写流水，由 main 启动。
4. 站内通知：状态变更（认领提交、核验通过、归还、关闭、举报处理）在事务内生成通知；`GET /api/v1/notifications`、`POST /api/v1/notifications/read-all` 拉取/标记已读。
5. 统计报表：`GET /api/v1/admin/stats?dimension=category|status|date` 返回汇总。

数据库新增 `item_flags` 与 `notifications` 表及索引，迁移幂等；调度间隔与超期阈值由 `SCHEDULER_INTERVAL`、`SCHEDULER_OVERDUE` 配置。

### 规模与质量
当前非测试生产 .go 文件 38 个、有效代码约 2700 行，落在第一次扩写目标区间；全部新增文件、类型与函数均被 API、业务服务、后台任务或启动流程真实调用。
