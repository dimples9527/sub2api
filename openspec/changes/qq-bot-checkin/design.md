# QQ 群签到（官方机器人）方案设计

## 1. 总体链路

```
QQ 群成员发消息
  → QQ 开放平台（WebSocket 事件：GROUP_MESSAGE_CREATE / GROUP_AT_MESSAGE_CREATE）
  → 机器人网关 backend/cmd/qq-bot-gateway（出站长连接，无需公网入口）
  → POST /api/v1/bot/qq-checkin/{bind|checkin|status|balance|unbind}（X-Bot-Token 鉴权）
  → QQBotCheckInService（命令解析、绑定、冷却、文案）
  → CheckInService.CheckIn(ctx, userID)（现有发奖/防重/审计）
  → 网关按 msg_id 调用 QQ 开放平台 /v2/groups/{group_openid}/messages 被动回复
```

网关与 sub2api 解耦：网关只做协议适配与转发，所有业务规则、文案、配置都在 sub2api。

## 2. 身份标识与绑定关系

- 官方群事件里用户身份是 **openid**（非 QQ 号）。绑定主键取事件 `author.id`；若事件未带 `author.id`，回退 `author.member_openid`。`group_openid` 只用于群白名单、日志和审计。
- 联调时必须验证：同一用户在不同群、@ 与全量事件中的 openid 是否一致。若 `author.id` 不可用或跨群不稳定，再切换为 `(group_openid, member_openid)` 作为绑定键（服务层封装 `resolveOpenID(event)`，切换只改一处）。
- 关系约束：`(platform, openid)` 唯一、`(platform, user_id)` 唯一，实现一对一；重新绑定在事务内删除旧关系后插入新关系。

## 3. 数据模型（迁移 `270_create_checkin_qq_bot_tables.sql`）

沿用签到模块写法：原生 SQL，不改 ent schema。

```sql
CREATE TABLE IF NOT EXISTS checkin_qq_bindings (
    id                 BIGSERIAL PRIMARY KEY,
    platform           VARCHAR(16) NOT NULL DEFAULT 'qq_official',
    openid             VARCHAR(128) NOT NULL,
    user_id            BIGINT NOT NULL,
    bound_group_openid VARCHAR(128) NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS checkin_qq_bindings_openid_key
    ON checkin_qq_bindings (platform, openid);
CREATE UNIQUE INDEX IF NOT EXISTS checkin_qq_bindings_user_key
    ON checkin_qq_bindings (platform, user_id);
CREATE INDEX IF NOT EXISTS checkin_qq_bindings_user_idx
    ON checkin_qq_bindings (user_id);

CREATE TABLE IF NOT EXISTS checkin_qq_bind_codes (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    code       VARCHAR(8) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS checkin_qq_bind_codes_active_code_key
    ON checkin_qq_bind_codes (code) WHERE used_at IS NULL;
CREATE INDEX IF NOT EXISTS checkin_qq_bind_codes_user_idx
    ON checkin_qq_bind_codes (user_id, created_at DESC);
```

- 生成绑定码时：先把该用户未使用的旧码置为已用（或删除），并清理过期未用码，再插入新码，确保「重新生成使旧码失效」且活跃码唯一。
- 绑定码使用 `crypto/rand` 生成 6 位数字（含前导零），碰撞时重试。

## 4. 配置（设置键 `qq_bot_checkin_config`）

存 `settings` 表（与 `checkin_config` 同套 SettingRepository 读写）。

```json
{
  "enabled": false,
  "bot_token": "",
  "group_whitelist": [],
  "cooldown_seconds": 3,
  "max_requests_per_minute": 20,
  "bind_code_ttl_minutes": 10,
  "triggers": {
    "checkin": ["签到"],
    "status": ["查询", "我的签到"],
    "balance": ["余额", "查询余额"],
    "unbind": ["解绑"],
    "bind_guide": ["绑定", "怎么绑定", "绑定教程"],
    "bind_prefix": "绑定"
  }
}
```

- 校验：`bot_token` 去空白；`group_whitelist` 去空、去重、≤200 项；`cooldown_seconds` 0–60；`max_requests_per_minute` 1–120；`bind_code_ttl_minutes` 1–60；`enabled=true` 时要求 `bot_token` 非空且长度 ≥16。
- 触发词校验：各类去空、去重、长度 ≤32 字符、每类 ≤20 个；跨动作不可重复；`checkin` 至少保留 1 个；`bind_prefix` 必填且不得与完整触发词相同（`bind_guide` 允许与 `bind_prefix` 相同）；`bind_guide` 是绑定引导触发词（命中后回复绑定步骤，不消耗绑定码，默认「绑定 / 怎么绑定 / 绑定教程」）；`status/balance/unbind` 允许留空表示停用该指令。旧配置缺少 `triggers`（零值）时回落默认触发词，升级行为不变；绑定引导文案会跟随配置的绑定前缀生成。
- 回复模板校验（`replies`）：共 13 项模板（`bind_guide` / `bind_usage` / `bind_invalid` / `bind_success` / `bind_conflict` / `checkin_success` / `checkin_already` / `status` / `balance` / `unbind_success` / `unbind_not_found` / `next_milestone_hint` / `all_unlocked_hint`），单项去首尾空白后 ≤500 字符；留空或旧配置缺少该字段时逐项回落 `DefaultQQBotReplyTemplates()` 默认文案。支持占位符 `{prefix}`、`{checkin_trigger}`、`{points}`、`{streak}`、`{points_earned}`、`{month_points}`、`{total_days}`、`{month_days}`、`{days_to_next}`、`{next_points}`、`{next_hint}`、`{points_balance}`、`{balance}`、`{state}`；模板由 sub2api 单次替换渲染（不递归展开），网关不感知文案。`【脱敏账号】`前缀由服务端在模板结果前追加，未绑定引导与绑定码格式/无效提示不加前缀。
- 管理端 GET 只返回 `bot_token_set: true/false`（不回显明文）；PUT 时 `bot_token` 为空表示保持原值，非空则覆盖。
- 服务读取配置可加 10 秒内存缓存（后台保存后最迟 10 秒生效，可接受；或复用 SettingRepository 无缓存直接读，实现时按简单优先）。

## 5. 接口契约

### 5.1 用户端（JWT，挂在签到路由组）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/check-in/qq/bind-code` | 生成 6 位绑定码，返回 `{code, expires_at}`；使旧码失效 |
| GET | `/api/v1/check-in/qq/binding` | 返回 `{bound, platform, openid_masked, bound_at}`；未绑定 `bound=false` |
| DELETE | `/api/v1/check-in/qq/binding` | 解绑当前用户；未绑定时幂等成功 |

### 5.2 机器人回调（无 JWT，按动作拆分的最小权限接口）

所有接口均 `POST`，Header `X-Bot-Token`，应用 `panelRateLimiter.PublicIP()`（IP 限流）+ 服务内按 openid 的冷却与每分钟配额（`max_requests_per_minute`）。**不接收 `user_id` 参数**，身份只能由请求里的 `openid` 经绑定表解析；请求体使用严格 JSON（未知字段拒绝）并限制 4KB。

| 方法 | 路径 | 请求体 | 后端能力范围（仅此而已） |
|------|------|--------|--------------------------|
| GET | `/api/v1/bot/qq-checkin/commands` | 无（仅 `X-Bot-Token`） | 只返回后台配置的触发词 `{triggers}`，供网关定时拉取；不含任何账号数据或密钥 |
| POST | `/api/v1/bot/qq-checkin/bind` | `{event_id, openid, group_openid, code}` | 消费一次性绑定码，仅写绑定表与绑定码表 |
| POST | `/api/v1/bot/qq-checkin/checkin` | `{event_id, openid, group_openid}` | 绑定账号执行当日签到（复用现有事务与唯一索引） |
| POST | `/api/v1/bot/qq-checkin/status` | `{event_id, openid, group_openid}` | 只读：签到状态汇总 + 账户余额 |
| POST | `/api/v1/bot/qq-checkin/balance` | `{event_id, openid, group_openid}` | **只读**：仅 `SELECT users.balance`，不返回任何其它字段 |
| POST | `/api/v1/bot/qq-checkin/unbind` | `{event_id, openid, group_openid}` | 仅删除当前 openid 的绑定记录 |

- 命令文本识别放在**网关**：网关每 30 秒从 `GET /api/v1/bot/qq-checkin/commands` 拉取后台触发词并缓存（拉取失败沿用当前值，启动时为默认触发词），按配置精确匹配后调用对应接口；未命中的文本不调用任何后端接口（为后续 AI 对话预留网关侧分支）。
- 统一响应：`{"code":0,"data":{"reply":"回复文本，空串表示不回复"}}`，`reply` 之外不返回任何账号资料、openid 列表或记录明细（`status` 也不返回 `records` 全量日期）。
- 每个端点仅调用对应的服务方法，不做通用查询/通用 SQL；所有 SQL 均为固定语句 + 参数绑定，无动态表名、列名或排序。签到写操作仅限现有 `checkin_records` 插入 + `users.balance` 累加 + 审计；读接口不写业务表。

| 情况 | HTTP | 处理 |
|------|------|------|
| 令牌缺失/错误 | 401 | 不处理，不回复；网关只记日志 |
| 功能未开启 / 群不在白名单 | 403 | 不处理，不回复；网关记录 group_openid 便于管理员加白名单 |
| 参数非法/未知字段/超大请求体 | 400/413 | 不回复 |
| 超过按人冷却或每分钟配额 | 200 | `reply` 为空，不处理 |
| 正常 | 200 | `reply` 为空则网关不回复 |

说明：统一用 HTTP 状态码表达拒绝，避免在回复里暴露配置细节。

### 5.3 管理端（adminAuth，挂在 admin settings 组）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/admin/settings/check-in/qq-bot` | 返回配置（token 脱敏为 `bot_token_set`） |
| PUT | `/api/v1/admin/settings/check-in/qq-bot` | 校验并保存；失败返回可读中文错误 |

## 6. 命令与文案

文本预处理（网关侧）：去首尾空白、全角空格转半角、连续空白压缩为一个空格；去掉 `<@!xxx>` / `<@xxx>` mention 占位与常见句尾标点；命中下表才调用对应接口，其余文本不请求 sub2api。

| 输入（群内） | 网关调用 | 回复（中文，服务端拼装） |
|------|------|--------------------------|
| `签到` | 查绑定 → `CheckInByBot` | 成功：`【脱敏账号】签到成功 +50 积分，已连续 3 天，累计获得 150 积分（本月 150 积分），再签 4 天可领 600 积分`（每日积分在后台配置的 50–100 区间随机）；已签：`【脱敏账号】今天已经签过啦，已连续 3 天，明天再来～`；未绑定：`该 QQ 尚未绑定账号。绑定步骤：1）打开 sub2api 网页并登录；2）进入「签到中心」→「QQ 群签到」；3）点击「生成绑定码」；4）在本群发送「绑定 你的6位绑定码」（例如：绑定 123456）。` |
| `绑定 123456`（或仅发 `绑定` 等以绑定开头的文本） | 校验码 → 事务内替换绑定 | 成功：`【脱敏账号】绑定成功！之后在群里发送「签到」即可自动签到`；格式不对（如只发 `绑定`）：回复同样的绑定步骤说明；错码/过期/已用：`绑定码无效或已过期，请到 sub2api 签到中心 →「QQ 群签到」重新生成绑定码，再在本群发送「绑定 你的6位绑定码」。` |
| `查询` / `我的签到` | 查绑定 → GetStatus + 用户余额 | 未绑定同签到提示；已绑定：`【脱敏账号】今日已签到/未签到 · 连续 3 天 · 累计 12 天 · 本月 5 天 · 再签 4 天可领 600 积分 · 积分 150 · 余额 $12.34` |
| `余额` / `查询余额` | 查绑定 → 读取 `users.balance` | 未绑定同签到提示；已绑定：`【脱敏账号】当前账户余额：$12.34` |
| `解绑` | 删当前 openid 绑定 | 成功：`【脱敏账号】已解绑，之后不再自动签到`；未绑定：`当前 QQ 尚未绑定账号` |
| 其它文本 | 忽略 | 空串（不回复） |

- 金额展示沿用签到页现有 `$x.xx` 格式。
- 未绑定时的绑定码示例固定写「绑定 123456」，不照抄用户输入。
- 回复前缀：已绑定用户的签到/已签/查询/余额/绑定成功/解绑成功回复统一加 `【脱敏账号】` 前缀（优先脱敏用户名，其次脱敏邮箱，都为空回退「用户 ID」）；未绑定引导、错码提示不带前缀。QQ 官方群消息事件不提供用户昵称，因此使用绑定账号的脱敏信息。

## 7. 关键流程

**绑定（事务）**：查 `code` 且 `used_at IS NULL` 且 `expires_at > NOW()` → 不存在则失败；存在：删除 `(platform, user_id)` 旧绑定与 `(platform, openid)` 旧绑定 → 插入新绑定（记录 `bound_group_openid`）→ 该码置 `used_at = NOW()` → 提交 → 写审计 `user.qq_bind`（extra: openid, group_openid）。

**签到**：`CheckInService` 增加 `CheckInByBot(ctx, userID, openid, groupOpenID)`，与 `CheckIn` 共用内部实现（计算连签/发奖/写库），仅审计改为 `AuthMethod = "qq_bot"`，`Path = "/api/v1/bot/qq-checkin"`，`Extra` 增加 `via: "qq_bot"`、`openid`、`group_openid`。`ErrAlreadyCheckedIn` 时再取 `GetStatus` 拼「已签」文案。

**限流与幂等**：每个 bot 请求（带 `event_id` 时）按 `event_id` 去重 60 秒；按 openid 冷却（`cooldown_seconds`）与每分钟配额（`max_requests_per_minute`，滑动窗口内存实现），超限直接返回空 `reply` 且不触达仓储层；内存表超过 4096 条时清理过期项。单实例部署默认，多实例部署需换 Redis（代码注释与部署文档注明）。

## 8. 机器人网关（独立进程）

位置：`backend/cmd/qq-bot-gateway/` + `backend/internal/qqbotgateway/`。零新增第三方依赖（HTTP 标准库 + 已有 `github.com/coder/websocket`）。

配置（环境变量）：`QQBOT_APP_ID`、`QQBOT_APP_SECRET`、`QQBOT_API_BASE_URL`（如 `http://127.0.0.1:8080`）、`QQBOT_BOT_TOKEN`、`QQBOT_ALLOWED_GROUP_IDS`（可选，逗号分隔，网关预过滤）、`QQBOT_LOG_LEVEL`。

运行逻辑：
1. `POST https://bots.qq.com/app/getAppAccessToken` 取 `access_token`，到期前 60 秒刷新。
2. `GET https://api.sgroup.qq.com/gateway` 获取 WS 地址，连接后按 op 码交互：op10 Hello（读 heartbeat_interval）→ op2 Identify（`token: "QQBot <access_token>"`，`intents` 取 `GROUP_AND_C2C_EVENT (1<<25)`）→ op1 心跳 / op11 ACK；op7 重连、op9 重新 Identify。
3. 只处理 `GROUP_AT_MESSAGE_CREATE`、`GROUP_MESSAGE_CREATE`；忽略机器人自身消息与空文本。
4. 网关识别命令后转发 `{event_id, openid, group_openid}`（`绑定` 额外带 `code`）到对应的单一动作接口；仅 `reply` 非空时调用 `POST /v2/groups/{group_openid}/messages`，体为 `{msg_id, msg_seq: 1, msg_type: 0, content}`（被动回复，60 分钟内最多 5 条，本场景每条用户消息只回 1 条）。
5. 失败仅记日志（含 group_openid、消息 ID、状态码），不打印 token；被动回复失败不重试多次。
6. 进程内 `/healthz` 可选（默认关闭）。

## 9. 管理端与用户端页面

- 用户端 `CheckInView.vue`：「我的签到」卡片底部加「QQ 群签到」小节：未绑定 → 说明 + 「生成绑定码」按钮 → 显示 6 位码、剩余有效期倒计时、提示语「在 QQ 群发送：绑定 123456」；已绑定 → 「已绑定 · 解绑」按钮。样式沿用页面 `--ci-*` 变量、现有按钮与 Icon 组件，不修改公共组件。
- 管理端 `CheckInConfigView.vue`：在现有签到档位配置下新增「QQ 机器人签到」区：启用开关、Bot 调用令牌（password 输入，留空不改）、群白名单（textarea 每行一个 group_openid）、冷却秒数、绑定码有效期；顶部保存按钮统一保存（或独立保存按钮，实现时按页面现有交互统一）。附说明：QQ 群主需在群成员资料页把机器人「可获取群聊消息范围」设为获取全部信息，未开启时仅 @机器人 可触发。

## 10. 部署与联调步骤

1. 在 QQ 开放平台创建机器人，记录 AppID / AppSecret，事件接入选 WebSocket；个人主体可把机器人拉进自己是群主/管理员的群。
2. sub2api 完成本变更后，管理员在后台开启功能、填入 Bot Token（与网关环境变量一致）、配置群白名单（首次可从网关日志获取 group_openid）。
3. 部署网关：`go build ./cmd/qq-bot-gateway` 产物 + systemd（可参考 `deploy/sub2api.service` 新增 `deploy/qq-bot-gateway.service`）或同机容器；与 sub2api 同内网。
4. 群主在 QQ 群内打开机器人资料页：消息范围 = 获取全部信息；确认允许在群内发言。
5. 测试群联调：绑定 → 签到 → 重复签到 → 查询 → 解绑；并验证网页与 QQ 并发签到的唯一性。
