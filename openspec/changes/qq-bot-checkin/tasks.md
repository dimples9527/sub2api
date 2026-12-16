# QQ 群签到（官方机器人）改动清单

> 标记说明：[新增] 新文件；[修改] 既有文件改动；[生成] 工具生成。评审通过后按此清单执行。

## A. 数据库

| 文件 | 操作 | 内容 |
|------|------|------|
| `backend/migrations/270_create_checkin_qq_bot_tables.sql` | [新增] | `checkin_qq_bindings`（唯一索引 `(platform, openid)`、`(platform, user_id)`）、`checkin_qq_bind_codes`（活跃码部分唯一索引）；原生 SQL，不改 ent schema，写法对齐 `269_create_checkin_records.sql` |

## B. 后端仓储层

| 文件 | 操作 | 内容 |
|------|------|------|
| `backend/internal/repository/qq_bot_repo.go` | [新增] | `NewQQBotRepository(db)`，原生 SQL 实现服务层接口：查/建/覆盖绑定、按 openid 查 user、按 user 查绑定、创建绑定码（先失效旧码并清过期码）、按 code 查有效码、标记已用、读取 `users.balance`（`GetUserBalance`）；风格对齐 `checkin_repo.go` |
| `backend/internal/repository/wire.go` | [修改] | ProviderSet 增加 `NewQQBotRepository`（1 行） |

## C. 后端服务层

| 文件 | 操作 | 内容 |
|------|------|------|
| `backend/internal/service/qq_bot_checkin_config.go` | [新增] | `QQBotCheckInConfig` 结构、默认值（关闭/空令牌/空白名单/冷却 3s/TTL 10min）、校验、`GetQQBotCheckInConfig`/`UpdateQQBotCheckInConfig`、token 脱敏辅助 |
| `backend/internal/service/qq_bot_checkin_service.go` | [新增] | `NewQQBotCheckInService(repo, checkIn, settings, audit)`；`CreateBindCode`、`GetBinding`、`Unbind`、`HandleEvent`（文本归一、命令解析、令牌/开关/白名单校验、冷却与 event_id 去重、签到/查询/余额/解绑/绑定文案拼装） |
| `backend/internal/service/checkin_service.go` | [修改] | 拆出内部 `checkIn(ctx, userID, auditMeta)`；新增 `CheckInByBot(ctx, userID, openid, groupOpenID)`，审计 `auth_method=qq_bot`、`path=/api/v1/bot/qq-checkin`、`extra.via=qq_bot`；`CheckIn` 签名与行为不变 |
| `backend/internal/service/audit_log.go` | [修改] | 新增常量 `AuditAuthMethodQQBot = "qq_bot"`（1 行） |
| `backend/internal/service/domain_constants.go` | [修改] | 新增 `SettingKeyQQBotCheckInConfig = "qq_bot_checkin_config"`（1 行） |
| `backend/internal/service/wire.go` | [修改] | ProviderSet 增加 `NewQQBotCheckInService`（1 行），不改 `NewCheckInService` 构造签名 |
| 触发词配置（追加） | [已完成] | `QQBotCheckInConfig` 增加 `triggers`（checkin/status/balance/unbind/bind_prefix）与校验；`GET /api/v1/bot/qq-checkin/commands`（仅 X-Bot-Token）返回触发词；网关每 30 秒拉取并按配置解析命令（默认触发词兜底）；管理端签到配置页新增触发词输入；旧配置无 triggers 时回落默认值 |
| `backend/internal/service/qq_bot_checkin_config_test.go` | [新增] | 默认值、合法/非法校验、token 脱敏、留空不改 token |
| `backend/internal/service/qq_bot_checkin_service_test.go` | [新增] | 绑定码生成/过期/重生成失效；绑定成功/错码/已用；重复绑覆盖；签到成功/已签/未绑定/冷却；查询（含余额）/余额命令/解绑；白名单与开关拒绝；文案关键字段断言 |

## D. 后端 Handler / 路由 / Wire

| 文件 | 操作 | 内容 |
|------|------|------|
| `backend/internal/handler/qq_bot_checkin_handler.go` | [新增] | `NewQQBotCheckInHandler`：JWT 用户绑定三接口（`GetBindCode`/`GetBinding`/`Unbind`）、机器人事件回调（`HandleBotEvent`，常量时间比较 `X-Bot-Token`）、管理员配置读写（`GetAdminConfig`/`UpdateAdminConfig`） |
| `backend/internal/handler/handler.go` | [修改] | `Handlers` 增加 `QQBotCheckIn *QQBotCheckInHandler` 字段（1 行） |
| `backend/internal/handler/wire.go` | [修改] | ProviderSet 增加 `NewQQBotCheckInHandler`；聚合函数新增参数并赋值（最小接入） |
| `backend/internal/server/routes/checkin.go` | [修改] | JWT 组内追加 `POST /qq/bind-code`、`GET /qq/binding`、`DELETE /qq/binding` |
| `backend/internal/server/routes/qq_bot_checkin.go` | [新增] | `RegisterQQBotCheckInRoutes(v1, h, panelRateLimiter)`：无 JWT 的按动作最小权限接口 `POST /api/v1/bot/qq-checkin/{bind,checkin,status,balance,unbind}`，统一加 `panelRateLimiter.PublicIP()` |
| `backend/internal/server/router.go` | [修改] | 调用 `routes.RegisterQQBotCheckInRoutes(v1, h, panelRateLimiter)`（1 行） |
| `backend/internal/server/routes/admin.go` | [修改] | `adminSettings` 组新增 `GET/PUT /check-in/qq-bot`（2 行） |
| `backend/internal/handler/qq_bot_checkin_handler_test.go` | [新增] | 令牌缺失/错误 401、未开启/非白名单 403、参数错误 400、空 reply 200、JWT 未登录 401、管理端无权限拦截 |
| `backend/internal/server/routes/*_test.go` | [修改/新增] | 追加路由注册断言（新路由存在且无 JWT 的只有 bot 回调） |
| `backend/cmd/server/wire_gen.go` | [生成] | 执行 `go run github.com/google/wire/cmd/wire ./cmd/server`，不手工编辑，确认 diff 仅新增 provider 相关行 |

## E. 机器人网关（独立进程）

| 文件 | 操作 | 内容 |
|------|------|------|
| `backend/cmd/qq-bot-gateway/main.go` | [新增] | 读环境变量、启动网关与优雅退出（信号处理） |
| `backend/internal/qqbotgateway/config.go` | [新增] | 环境变量解析与必填校验（AppID/Secret/API Base/Bot Token，可选群白名单） |
| `backend/internal/qqbotgateway/token.go` | [新增] | 获取/缓存/提前 60 秒刷新 QQ access_token（`bots.qq.com/app/getAppAccessToken`） |
| `backend/internal/qqbotgateway/gateway.go` | [新增] | 拉取 `/gateway` 地址、WebSocket 连接、op10/op2/op1/op11 处理、op7/op9 重连与重新 Identify；用已有 `github.com/coder/websocket` |
| `backend/internal/qqbotgateway/dispatch.go` | [新增] | 事件解析（GROUP_AT_MESSAGE_CREATE / GROUP_MESSAGE_CREATE）、忽略自身消息、文本归一（去 mention、空白归一）、消息 ID 去重 |
| `backend/internal/qqbotgateway/client.go` | [新增] | 调 sub2api 回调（带 `X-Bot-Token`、5 秒超时）与 QQ 被动回复（`/v2/groups/{group_openid}/messages`，`msg_id` + `msg_seq:1` + `msg_type:0`） |
| `backend/internal/qqbotgateway/*_test.go` | [新增] | 文本归一、事件类型过滤、openid 取值（author.id → member_openid 回退）、回复请求体、去重、环境变量校验；不依赖真实 QQ 接口 |
| `deploy/qq-bot-gateway.service` | [新增] | systemd 单元样例（参考 `deploy/sub2api.service`，EnvironmentFile 存凭据） |
| `deploy/` 下部署说明或 README 段落 | [新增/修改] | 网关环境变量、获取 group_openid 的方法、QQ 群主开权限步骤 |

## F. 前端

| 文件 | 操作 | 内容 |
|------|------|------|
| `frontend/src/api/checkin.ts` | [修改] | 新增类型与请求函数：`getQQBotBinding`、`createQQBotBindCode`、`unbindQQBot`；管理端 `getQQBotCheckInConfig`、`updateQQBotCheckInConfig`（token 用 `bot_token_set` 标识，提交留空不改） |
| `frontend/src/views/user/CheckInView.vue` | [修改] | 「我的签到」卡片底部增加「QQ 群签到」小节：未绑定显示说明 + 生成绑定码按钮，生成后显示 6 位码 + 剩余有效期倒计时 + 群内发送提示；已绑定显示状态 + 解绑按钮；操作反馈统一用 `appStore.showSuccess/showError`；样式只用页面既有 `--ci-*` 变量和现有组件，不改公共组件 |
| `frontend/src/composables/useCheckIn.ts` | [修改] | 可选：封装 QQ 绑定状态/绑定码倒计时，若逻辑简单直接放页面内则不改（实现时按最小改动决定） |
| `frontend/src/views/admin/QQBotCheckInConfigView.vue` | [新增] | QQ 机器人签到独立配置页（开关、令牌、白名单、冷却、每分钟上限、绑定码有效期、触发词配置）；路由 `/admin/qq-bot-checkin`，收纳在左侧「签到管理」目录下；原 `CheckInConfigView.vue` 恢复为只含签到奖励配置 |
| `frontend/src/views/admin/CheckInConfigView.vue` | [还原] | 不再内嵌 QQ 机器人配置（QQ 配置迁移到独立页面）；该文件保持原样 |
| `frontend/src/components/layout/AppSidebar.vue`、`frontend/src/router/index.ts` | [修改] | 菜单「签到管理」目录新增子项「QQ 机器人签到」及对应路由（最小接入，用户明确要求按目录收纳） |
| `frontend/src/views/admin/AuditLogView.vue` | [修改] | 「认证方式」下拉新增 `qq_bot`（QQ Bot）筛选项（用户确认） |
| `frontend/src/i18n/locales/zh/checkin.ts`、`en/checkin.ts` | [修改] | 新增 `checkin.qqBind.*` 文案键（标题、说明、生成、绑定码提示、倒计时、已绑定、解绑、操作结果等），中英键一致 |
| `frontend/src/i18n/locales/zh/admin/checkInConfig.ts`、`en/admin/checkInConfig.ts` | [修改] | 在现有 `checkInConfig` 顶层键下新增 QQ 机器人配置相关文案（注意不要误套 `admin` 层，目录文件顶层键与 locale 组装方式以现有文件为准） |
| 现有前端测试 | [修改/新增] | 若签到页/配置页已有单测或 i18n 键校验，补充新增文案键与 API 类型断言 |

## G. 改动归类说明（对照仓库协作规则）

**非框架业务代码（全部新增为主）**
- 后端：`repository/qq_bot_repo.go`、`service/qq_bot_checkin_*.go`、`handler/qq_bot_checkin_handler.go`、`routes/qq_bot_checkin.go`、迁移脚本、网关 `cmd/qq-bot-gateway` 与 `internal/qqbotgateway`。
- 签到中心既有业务文件：`checkin_service.go`、`checkin_handler.go`（如需改）、`routes/checkin.go`、`admin.go` 签到管理子组、前端签到页面/接口/文案。

**框架接入代码（均为最小接入，无替代入口）**
- `handler/handler.go`、`handler/wire.go`、`service/wire.go`、`repository/wire.go`、`wire_gen.go`：依赖注入聚合。
- `server/router.go`（1 行注册）、`server/routes/admin.go`（2 行管理路由）。
- `service/domain_constants.go`（1 个设置键常量）、`service/audit_log.go`（1 个审计方式常量）。
- 不修改任何框架数据表结构、不改 ent schema、不改全局中间件、不修改公共前端组件与主题实现。

## H. 验证清单

**后端**
- `go build ./...`（含 `cmd/qq-bot-gateway`）
- `go test ./internal/service/ -run "QQBot|CheckIn"`
- `go test ./internal/handler/ -run QQBot`
- `go test ./internal/qqbotgateway/...`
- `go vet ./internal/qqbotgateway/... ./internal/service/...`
- Wire 重跑后 `git diff cmd/server/wire_gen.go` 仅含新增 provider 相关行

**前端**
- `pnpm lint`、`pnpm typecheck`、`pnpm check:i18n`、`pnpm test:run`（若工作区存在既有 WIP 失败需在结果中单独说明）

**联调（测试群 + QQ 沙箱）**
1. 网关日志出现连接成功与心跳；群内发消息能收到转发日志。
2. 未绑定发「签到」→ 收到绑定引导，无 `checkin_records` 新增。
3. 网页取码 → 群内 `绑定 <码>` → 成功；伪码/过期码/重复用码提示正确。
4. 群内「签到」→ 成功回复数字与网页一致；`checkin_records` 与 `users.balance` 仅增一次；审计 `auth_method=qq_bot`。
5. 同日再签、网页+QQ 并发签到 → 仅一次成功。
6. 「查询」与网页一致（含余额）；「余额」返回与账户一致的金额；「解绑」后签到提示未绑定。
7. 后台敏感配置验证：关闭功能、改错 token、非白名单群 → 无回复；后台 GET 不回显 token 明文。
8. 网关重启自动重连；sub2api 重启后绑定仍有效。
9. QQ 官方能力确认项：`author.id` 跨群/两种事件稳定性；全量消息事件订阅与权限；被动回复次数未超限（每条用户消息仅 1 条回复）。

## I. 建议实施顺序

1. 迁移 + 仓储 + 服务 + 单测
2. Handler + 路由 + Wire + 单测
3. 机器人网关 + 单测 + 部署文件
4. 前端用户端与管理端 + 文案
5. 联调、回归测试、提交（提交前征得用户同意，提交信息用中文类型前缀）
