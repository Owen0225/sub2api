# Sub2API 维护分支

维护仓库：https://github.com/Owen0225/sub2api  
上游仓库：https://github.com/Wei-Shaw/sub2api

## 分支约定

- `main`：已验证的上游代码与本仓库补丁，供后续构建使用。
- `deployed/0.2.30-f96ee4b44`：当前部署源码快照，提交 `f96ee4b44`，同步上游 `bbdd6de93`（v0.2.30）。生产容器于 `2026-12-17T21:46:35Z` 启动，镜像 `sub2api:0.2.30-f96ee4b44`（linux/amd64）。仅重建 `sub2api`，PostgreSQL 和 Redis 未重启。容器 healthy，外部 `/health`、Web `/` 和已转发的网关请求均观察到 HTTP 200，公开版本为 `0.2.30`。数据库、环境文件与 Compose 配置备份在部署目录下的 `upgrade-0.2.30-f96ee4b44/`，旧镜像 `sub2api:0.2.28-1b64274ab` 保留供应用回滚。
- `deployed/0.2.28-1b64274ab`：上一部署源码快照，提交 `1b64274ab`，同步上游 `fa5fcab5f`（v0.2.28），收敛采用上游 PR #7114/#9274 原生跨平台 `account_pool` 并通过同优先级 tie-breaker（`composite_pool_rank.go`）保持 `native → opencode_go → other` 顺序，同时保留 Composite `/v1/messages` 调度修复与 CC-family 断连默认取消补丁。2026-12-09 部署到 `192.168.31.254` Docker（compose `--no-deps` 仅重建 sub2api 服务），镜像 `sub2api:0.2.28-1b64274ab`（`Sub2API 0.2.28 (commit: 1b64274ab, built: 2026-12-09T00:05:46Z)`，linux/amd64，约 144MB）；容器 healthy，迁移 `243_ollama_cloud_channel_monitor_provider.sql` 自动应用成功，外部 `/health` 返回 `{"status":"ok"}`，Web `/` 与线上 `/v1/chat/completions` 请求均返回 200。验证门禁全通过：后端 `go test ./...`、`-tags=unit`、`-tags=integration`、Composite/Kimi/断连取消定向 `-race` 测试、`golangci-lint` v2.14.0（0 issues）、前端 pnpm 锁定安装/`lint:check`/`typecheck`/全量 Vitest（395 文件、3325 项）/`build`、7 项部署脚本测试及 `.github/release-tools` 校验。部署前数据库（PGDMP custom archive，111.3MB）、环境文件与 Compose 备份位于服务器 `/mnt/data/appdata/sub2api/upgrade-0.2.28-1b64274ab/`；旧镜像 `sub2api:0.2.26-3e83a0fe0` 保留供应用回滚。
- `deployed/0.2.26-3e83a0fe0`：上一部署源码快照，提交 `3e83a0fe0`，同步上游 `f53641e53`（v0.2.26），保留 Composite 跨平台回退与 CC-family 断连默认取消补丁，并收敛采用上游原生 Kimi `isKimiK31Model` 识别与前端 `AccountsView.sparkShadow.spec.ts` 断言修复。2026-11-29 部署到 `192.168.31.254` Docker（compose `--no-deps` 仅重建 sub2api 服务），镜像 `sub2api:0.2.26-3e83a0fe0`（`Sub2API 0.2.26 (commit: 3e83a0fe0, built: 2026-11-29T06:11:15Z)`，linux/amd64，约 143MB）；容器 healthy，外部 `/health` 返回 `{"status":"ok"}`，Web `/` 与线上流式 `/v1/chat/completions` 请求均返回 200。验证门禁全通过：后端常规 `go test ./...`、`-tags=unit`、`-tags=integration`、Composite/Kimi/断连取消定向 `-race` 测试、`golangci-lint` v2.14.0（0 issues）、前端 pnpm 锁定安装/`lint:check`/`typecheck`/全量 Vitest（392 文件、3251 项）/`build` 及 7 项部署脚本测试。上游同步无新增数据库迁移。部署前数据库（PGDMP custom archive）、环境文件与 Compose 备份位于服务器 `/mnt/data/appdata/sub2api/upgrade-0.2.26-3e83a0fe0/`；旧镜像 `sub2api:0.2.25-k31pro-20261124` 保留供应用回滚。
- `deployed/0.2.25-k31pro-20261124`：上一部署源码快照，提交 `00eaa6f55`，同步上游 `0f6671457`（v0.2.25）并将裸模型名 `k3.1-pro` 识别为 Kimi 原生模型，使 Kimi 为主渠道、同组 OpenCode Go 为可重试错误后备。2026-11-24 部署到 `192.168.31.254` Docker，镜像 `sub2api:0.2.25-k31pro-20261124`；容器 healthy，外部 `/health` 返回 `ok`，启动日志显示服务已监听。Go unit 与 integration 全通过，Composite 定向 race 测试通过，golangci-lint v2.14.0 无问题，前端 typecheck/build 通过，Vitest 388 个文件、3205 项全通过。上游同步无新增数据库迁移。部署前数据库、环境文件与 Compose 备份位于 `/mnt/data/appdata/sub2api/upgrade-0.2.25-k3.1-pro-20261124/`；旧镜像 `sub2api:0.2.23-06370606f` 保留供应用回滚。构建使用 linux/amd64、`--network=host`、NPM 镜像和阿里云 Go proxy。
- `deployed/0.2.23-06370606f`：上一部署源码快照，提交 `06370606f`（上游 v0.2.23 同步合并，见下方「v0.2.23 同步说明」；含 0.2.22-spark-cancel-20261117a 的断连取消默认开启语义）。2026-11-19 部署到 `192.168.31.254` Docker（compose `--no-deps` 仅重建 sub2api 服务），镜像 `sub2api:0.2.23-06370606f`（`Sub2API 0.2.23 commit: docker built: 2026-11-19T06:50:12Z`）；容器 healthy、`/health` 返回 ok、迁移 249–252 应用成功、流式/非流式 Chat Completions 冒烟 200，1 秒断开请求在 1000ms 完成响应（取消生效）。部署前数据库、环境文件与 Compose 备份位于服务器 `/mnt/data/appdata/sub2api/upgrade-0.2.23-06370606f/`；旧镜像 `0.2.22-spark-cancel-20261117a` 保留供回滚。构建注记：沿用 `--network=host` + `NPM_CONFIG_REGISTRY=https://registry.npmmirror.com`、`GOPROXY=https://mirrors.aliyun.com/goproxy/,direct`；前端构建 OOM（vite build JS heap 1.5GB 耗尽，exit 134），通过在 Dockerfile 前端构建步骤加 `NODE_OPTIONS=--max-old-space-size=6144` 解决（服务器上就地 sed 修改，本地仓库 Dockerfile 未改）。
- `deployed/0.2.22-spark-cancel-20261117a`：上一部署源码快照，提交 `e4bf73e82`（含上游 v0.2.22 同步合并 `48394c6b9`）。将客户端断连即取消改为**默认开启**：`cancelCCUpstreamOnClientDisconnect` 缺省 true，账号可用 `extra.cancel_upstream_on_client_disconnect=false` 退出以恢复"断开排水计费"语义；覆盖范围扩展至 `/v1/responses`（raw CC 回退路径，此前仅 Messages 与 raw Chat Completions）。取消请求按零 token 入账。2026-11-17 部署到 `192.168.31.254` Docker（compose `--no-deps` 仅重建 sub2api 服务），镜像 `sub2api:0.2.22-spark-cancel-20261117a`；健康检查通过。端到端验证：8000 token 流式请求 1 秒断开，sub2api 完成延迟由 95378ms 降至 144ms，引擎 Running ≤2s 回落、KV 归零。部署前数据库、环境文件与 Compose 备份位于服务器 `/mnt/data/appdata/sub2api/upgrade-0.2.22-spark-cancel-20261117a/`；旧镜像 `0.2.19-spark-cancel-20261103b` 保留供回滚。构建注记：docker 默认 bridge 网络内 goproxy.cn 拨号超时（宿主同地址正常，Go 代理回退不响应网络错误），改用 `--network=host` 构建并通过；前端 `NPM_CONFIG_REGISTRY=https://registry.npmmirror.com`、Go `GOPROXY=https://mirrors.aliyun.com/goproxy/,direct`。
- `deployed/0.2.19-spark-cancel-20261103b`：历史部署源码快照，提交 `a5bde7eaa`，同步上游 `4a4a83ee5` 并为本地 Spark 账号的 Messages 与 Chat Completions 流启用客户端断连即取消。2026-11-03 部署到 `192.168.31.254` Docker，镜像 `sub2api:0.2.19-spark-cancel-20261103b`；健康检查通过。账号 59、61 的 `extra.cancel_upstream_on_client_disconnect` 为 true；取消请求按零 token 入账。部署前数据库、环境文件与 Compose 备份位于服务器 `/mnt/data/appdata/sub2api/upgrade-spark-cancel-20261103/`；旧镜像保留供应用回滚。
- `deployed/0.2.16-42b2aa11`：历史部署源码快照，提交 `42b2aa11d3cdc873e514f3da7c30503a45c747ba`，基于上游 v0.2.16 并含 Composite Messages dispatch 修复。2026-10-16 部署到 `192.168.31.254` Docker；健康检查及 `/v1/messages`、Chat Completions 冒烟测试通过。部署记录和备份位于服务器 `/mnt/data/appdata/sub2api/upgrade-0.2.16-42b2aa11/`。
- `deployed/0.2.16-9696082a`：上一部署源码快照，提交 `9696082a2c8c59626d8a742cd2f75a1ae22cf49c`，基于上游 v0.2.16 并保留 Composite 补丁。2026-10-15 部署；旧容器保留用于应用回滚，部署记录和备份位于服务器 `/mnt/data/appdata/sub2api/upgrade-0.2.16-9696082a2/`。
- `deployed/0.2.15-c85c184f`：上一部署源码快照，提交 `c85c184f389baa5aa586be32ad050da281e6ee9a`，基于上游 0.2.15；升级前通过 18 个隔离回退场景验证。
- `deployed/composite-20261008`：更早部署版本的源码快照，提交 `554b8ae72ddfa4c67babb750066695a2dcad5d6a`，基于上游 `0363b8cdba8cec3e2ba4b2dbd49c4481143fa55d`。保留所有历史部署快照。
- `maintenance/*`：同步上游或调整补丁的临时分支，通过验证后合并到 `main`。
- 本地 `origin` 指向维护仓库，`upstream` 指向原项目。保留上游历史与许可证，不强制覆盖已发布历史。

## 必须保留的 Composite 行为

原始补丁提交：`554b8ae72ddfa4c67babb750066695a2dcad5d6a`。

1. 对已识别的文本模型，优先原生平台；在同一分组内，只有明确声明相同公开模型映射的账号所属平台可以成为备用候选。
2. 原生 GLM 无可用账号或出现可重试上游错误时，依次尝试 OpenCode Go 和其他兼容候选。Ollama 可通过 Anthropic 兼容账号接入。
3. 支持 HTTP Messages、Chat Completions、Responses 及现有文本路径别名，覆盖流式和非流式请求。
4. 显式路由固定平台；未知的跨平台重名模型不猜测归属；用户额度、权限和策略错误不触发跨平台回退。
5. 客户端响应一旦提交或开始输出流式内容，不再切换。每次尝试恢复原请求并清理尝试状态，保留错误历史，最终账号负责计费。

核心回归测试位于 `backend/internal/server/routes/composite_failover_test.go`、`backend/internal/handler/composite_failover_signal_test.go`、`backend/internal/service/composite_route_resolver_test.go` 和 `backend/internal/service/composite_pool_rank_test.go`。

## v0.2.19 同步说明

- 同步上游 `a3298b46e`，保留 Composite 原生优先、精确模型声明候选、显式路由固定及响应提交后不回退的行为。
- 前端继续使用 pnpm 9 锁定依赖安装。
- 缓存刷新回归测试改用不启动后台 worker 的夹具，避免后台刷新干扰精确调用次数断言；不修改生产逻辑。
- 包含迁移 246–248：开启存量 Gemini/Antigravity 分组生图权限、增加受限管理密钥表、增加默认关闭的分组图片按张计费开关。部署前必须备份数据库及应用配置。
- 应用回滚可回切旧镜像；迁移 246 修改了存量配置，回切镜像不会撤销此配置变更。数据库恢复需单独评估新写入数据，不自动覆盖生产数据。

## v0.2.23 同步说明

- 基线 `e4bf73e8`（0.2.22-spark-cancel-20261117a）同步上游 `2af3f1e15`（v0.2.23，含 v0.2.20–v0.2.23 四个版本），保留 Composite 原生优先、精确模型声明候选、显式路由固定及响应提交后不回退的行为；客户端断连取消补丁（默认开启、`extra.cancel_upstream_on_client_disconnect=false` 退出、覆盖 `/v1/responses`）语义不变，上游仅重叠修改了同文件的 GPT-6.2 temperature/topP 处理。
- 上游 `2d20707f1` 重写了分组 Ultra Fast 说明文案并删除了 `service_tier=ultrafast` 字样，但未更新 `groupsOpenAIFast.spec.ts` 的断言；本地补丁 `7ea8fde33` 放宽该断言使其与文案一致，上游修复后应移除本地改动。
- 包含迁移 249–252：usage_logs api_key cost 索引、MCP OAuth、OpenAI cache write TTL、分组强制 Ultra Fast 门控、usage rollup 非阻塞重建、渠道 Ultra Fast 计价系数。部署前必须备份数据库及应用配置；迁移 249 为非事务索引创建。
- 后端全量测试（不带 -race，全绿）、Composite 三大回归、取消语义测试、golangci-lint、前端锁定安装、类型检查、全量 vitest（3147 用例）与构建均通过。上游 `internal/service` 包在 `-race` 下存在既有数据竞争（测试 stub 与 `gin.SetMode` 并发调用，纯净 upstream/main 同样复现，105 个用例受影响），非本次合并引入。

## v0.2.25 同步说明

- 从 `06370606f`（v0.2.23 部署快照）同步上游 `0f6671457`（v0.2.25），保留 Composite failover、断连取消及其他本地补丁。
- 分组 7 的 Kimi 与 OpenCode Go 都映射 `k3.1-pro`。新增 Kimi 内置模型识别后，Kimi 为确定主渠道，OpenCode Go 在可重试上游错误时作为后备；显式路由仍固定其指定平台。
- 上游同步包含 Models/Responses 工具搜索和来源元数据、请求字段冲突保护、上游计费探测等更新，无新增数据库迁移。
- 发布门禁：Go unit 全过；Go integration 在设置 `DOCKER_HOST=unix:///Users/owen/.colima/default/docker.sock` 与 `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` 后全过；Composite 定向 race 测试通过；golangci-lint v2.14.0 无问题；前端 pnpm 锁定安装、typecheck、全量 Vitest（388 个文件、3205 项）与构建通过。

## v0.2.26 同步说明

- 从 `bd672722a`（v0.2.25 部署后 main）同步上游 `f53641e53`（v0.2.26），合并提交 `3e83a0fe0`，无新增数据库迁移。
- 补丁收敛与保留：上游 PR #8355 已原生支持 Kimi K3.1 Pro（`isKimiK31Model`、Codex reasoning 与内置参考定价），同步时改用上游实现并移除 `composite_platform.go` 中的重复分支；上游亦修复了 `AccountsView.sparkShadow.spec.ts`，移除本地临时断言覆盖。Composite 原生优先与精确声明跨平台回退、Composite `/v1/messages` 跳过 OpenAI 默认调度映射、CC-family 断连默认取消（含 `/v1/responses` raw CC 回退）及 `groupsOpenAIFast.spec.ts` 本地测试断言均完整保留。
- 上游新增更新包括：AI Studio 工具调用 thought signature 补齐、Responses 工具请求 Chat-only 账号兼容性故障转移、粘性会话 CAS 写回保护、大请求内存生命周期优化、Antigravity `QUOTA_EXHAUSTED` 429 立即切号、Anthropic 流 `message_start` usage 与 URL 图片审核等。
- 发布门禁：后端 `go test ./...`、`-tags=unit`、`-tags=integration`（Colima Docker）、Composite/Kimi/断连取消定向 `-race` 测试、`golangci-lint` v2.14.0（0 issues）、前端锁定安装/`lint:check`/`typecheck`/全量 Vitest（392 文件、3251 项）/`build` 与 7 项部署脚本测试全通过。

## v0.2.28 同步说明

- 从 `b10d51558`（v0.2.26 部署后 main）同步上游 `fa5fcab5f`（v0.2.28），合并提交 `1b64274ab`。
- Composite 补丁收敛：采用上游 PR #7114 与 PR #9274 原生跨平台 `account_pool` 机制，移除旧 `backend/internal/server/routes/composite_failover.go` 并回退 `gateway.go`、`composite_model_route.go`、`composite_route_resolver.go`、`gateway_service.go`、`ops_error_logger.go`、`ops_upstream_context.go` 至上游实现；新增 `backend/internal/service/composite_pool_rank.go` 并在 `gateway_scheduling.go`、`openai_gateway_scheduling.go`、`openai_account_scheduler.go` 仅对 Composite `account_pool` 可识别模型增加同 `Priority` 后的 `native platform → opencode_go → other` 排序规则（显式 `Priority` 仍优先）。
- 其余本地补丁保留与退役：保留 Composite `/v1/messages` 跳过 OpenAI 默认 `gpt-5.x` 调度映射、`handleAnthropicFailoverExhausted` 的 `SetOpsUpstreamError` 记录、CC-family 断连默认取消（缺省开启、`extra.cancel_upstream_on_client_disconnect=false` 退出、覆盖 Messages/raw Chat Completions/Responses raw CC 回退且取消按零 token 入账，适配上游新增的 `account, upstreamModel` 参数）以及 `groupsOpenAIFast.spec.ts` 本地测试断言；退役并移除上游已修复的 `content_moderation_cyber_test.go` 与 `frontend/pnpm-lock.yaml` 本地差异（相对 `upstream/main` 收敛至 21 个文件）。
- 数据库迁移：包含 `243_ollama_cloud_channel_monitor_provider.sql`，部署前已备份数据库（PGDMP custom archive）、`.env` 与 `docker-compose.yml` 至 `/mnt/data/appdata/sub2api/upgrade-0.2.28-1b64274ab/`，容器启动后已自动应用。
- 发布门禁：后端 `go test ./...`、`-tags=unit`、`-tags=integration`（Colima Docker）、Composite/Kimi/断连取消定向 `-race` 测试、`golangci-lint` v2.14.0（0 issues）；前端锁定安装/`lint:check`/`typecheck`/全量 Vitest（395 文件、3325 项）/`build`；7 项部署脚本测试及 `.github/release-tools`（`test_release_matrix.py` 12/12 与 `release-images.sh` 语法检查）全通过。

## v0.2.30 同步说明

- 从 `66e02a21c` 同步上游 `bbdd6de93`（v0.2.29–v0.2.30），保留 Composite 同优先级原生平台优先、OpenCode Go 后备及 `/v1/messages` 跳过 OpenAI 默认映射的行为。
- Raw Chat Completions 保留上游两种读取模式的错误结果，在处理流空闲超时前判断客户端断连。CC 流式请求默认随断连取消并按零 token 计费；账号显式设置 `extra.cancel_upstream_on_client_disconnect=false` 时继续读取用量。回归测试覆盖两种读取模式和退出取消后的计费。
- 上游的 Anthropic 非流式断连处理与上述流式补丁独立：默认最多继续等待 1800 秒获取用量，`gateway.non_stream_client_disconnect_timeout=0` 可改为立即取消。可选的 `video_read` 桥接默认关闭。
- 验证通过：Go 1.27.5 常规、unit、integration 测试，Composite/Kimi/断连与超时定向 `-race`，`golangci-lint`（0 issues），前端锁定安装、lint、类型检查、Vitest（399 文件、3392 项）、构建，7 项部署脚本检查及发布工具测试。
- 无新增数据库迁移。部署前使用 `pg_restore` 校验备份目录和完整归档。应用回滚时将 Compose 镜像改回 `sub2api:0.2.28-1b64274ab` 并执行 `docker compose up -d --no-deps --pull never sub2api`，不覆盖数据库。

## 跟随上游

Codex 当前任务中的每日维护自动化负责检查 `upstream/main`，在维护分支合并更新、解决常规冲突并保留上述行为。通过检查后将更新合并到本仓库 `main`。若上游提供等价修复，应先验证行为与回归测试，再移除重复实现。

验证至少包含后端常规与 unit 测试、Composite 竞态检查、golangci-lint，以及涉及前端时的依赖锁定安装、类型检查、关键测试与构建；同时运行上游 CI 要求的可用检查。无法运行的检查必须说明，失败时不合并。

没有上游更新或需要处理的问题时保持安静；同步完成、出现测试失败或需要用户决策时通知。自动化由 Codex 调度，需要对应本机运行环境可用。

**同步仓库不会自动部署。每次部署必须先向用户说明版本、变更、验证与回滚方案，并获得确认。** 服务器凭据、访问令牌、生产数据和私有部署信息不得写入仓库或 Actions 日志。
