# 活动专题内容生产与交付模块

这是一个完全离线可运行的活动专题生产系统。运营、设计与审核人员可以在同一套版本和渠道规则下完成专题创建、多尺寸编辑、文案校验、审核、素材影响分析、版本恢复和本地交付包导出。

## 模块职责

- `internal/domain`：专题、模板、多尺寸草稿、审核状态机、素材授权、导出和版本不变量。
- `internal/service`：创建与派生版本、模板应用、尺寸同步、文案原子替换、审核、导出、素材替换、恢复和提醒用例。
- `internal/repository/postgres`：pgx 连接池、事务、乐观并发控制和 JSONB 持久化。
- `internal/repository/memory`：测试与演示使用的事务型内存实现。
- `internal/platform`：受控本地文件、SHA-256、本地交付包、通知文件和回调 outbox。
- `internal/transport/http`：Gin `/api/v1` 路由、validator 校验、分页/排序/筛选白名单和稳定错误响应。
- `web`：Vue 3、TypeScript、Vite、Pinia 中文运营工作台。
- `migrations`：可重复执行的 PostgreSQL 表结构和幂等演示模板。

## 本地启动

1. 复制 `.env.example` 中的环境变量到本地 shell，不要创建含真实密钥的提交文件。
2. 启动 PostgreSQL：`docker compose up -d database`。
3. 执行迁移和演示数据：`make migrate`。
4. 启动 Go API：`make run`。
5. 另开终端执行 `npm --prefix web ci` 和 `npm --prefix web run dev`。
6. 打开 `http://localhost:5173`。Vite 会把 API 请求代理到 `http://127.0.0.1:8080`。

不需要 PostgreSQL的快速演示可以在当前 shell 设置 `STORE_BACKEND=memory`。该模式不会持久化数据，生产运行仍默认 PostgreSQL。

## 配置

关键变量见 `.env.example`：

- `DATABASE_URL`：PostgreSQL 连接地址。
- `REQUEST_TIMEOUT`：单次 HTTP I/O 超时。
- `ATTACHMENT_ROOT` / `DELIVERY_ROOT`：本地素材与导出包目录。
- `NOTIFICATION_FILE` / `CALLBACK_FILE`：本地通知与回调 outbox JSONL。
- `MAX_UPLOAD_BYTES` / `ALLOWED_UPLOAD_MIME`：上传大小和类型白名单。
- `REMINDER_INTERVAL`：本地发布时间提醒轮询间隔。

## 迁移与演示数据

`scripts/migrate.ps1` 按文件名顺序执行 `migrations/*.sql` 并开启 `ON_ERROR_STOP`。所有建表和索引使用 `IF NOT EXISTS`，演示模板使用 `ON CONFLICT DO NOTHING`，重复执行不会覆盖已有业务数据。

需要运行仓储集成测试时，先对独立测试库执行迁移，然后设置 `TEST_DATABASE_URL`；测试会验证事务失败后专题记录不会残留。

## 接口示例

创建专题需要操作人头和幂等键：

```bash
curl -X POST http://localhost:8080/api/v1/campaigns \
  -H "Content-Type: application/json" \
  -H "X-Actor-ID: operator-local" \
  -H "X-Actor-Role: operator" \
  -H "Idempotency-Key: city-festival-v1" \
  -d '{"code":"city-festival","name":"城市生活节","starts_at":"2026-08-23T08:00:00Z","ends_at":"2026-08-25T08:00:00Z","channels":[{"channel_code":"web","display_name":"官网","allowed_formats":["png"],"dimensions":[{"code":"hero","width":1200,"height":480,"label":"主视觉"}]}]}'
```

列表接口统一支持 `page`、`page_size`、`sort`、`direction` 和各资源明确声明的筛选白名单。完整契约见 `api/openapi/openapi.yaml`。

## 状态规则

- 草稿和退回状态可提交审核；审核中可以退回、定稿或撤回。
- 定稿专题不能原地覆盖。后续修改必须调用派生版本接口创建新的草稿专题。
- 恢复只允许恢复可编辑状态快照；定稿或归档快照同样需要派生新版本。
- 所有状态变化和恢复都使用专题 `revision` 做乐观并发控制并写入操作审计。
- 导出前逐渠道、逐尺寸校验必填文案、素材授权、格式和专题版本。

## 测试与验证

```bash
go build ./...
go test ./...
go test -race ./...
go vet ./...
npm --prefix web test
npm --prefix web run build
```

当前基线已在 Windows/amd64、Go 1.26.2（模块声明 Go 1.24）和 Node 25.9.0 上执行上述命令。Go 单元/HTTP/事务测试、race、vet、前端 Vitest 与生产构建均通过；PostgreSQL 集成测试在未设置 `TEST_DATABASE_URL` 时按设计跳过。

## 安全与本地数据

服务包含 request_id、结构化日志、panic 恢复、CORS、安全响应头和优雅停机。附件文件名会清理，路径被限制在配置根目录，媒体类型和大小都必须命中白名单。`var/`、前端依赖、构建产物、缓存和 `.env` 已在 `.gitignore` 中排除；仓库不得提交密码、Token、运行期附件、通知或交付包。
