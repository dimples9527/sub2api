# 签到积分体系设计（checkin-points）

> 对应 proposal.md；以下按推荐方案 A（100 积分 = 余额 0.10）作为默认配置示例。
> 当前仅完成方案设计，**未开始改代码**，待参数确认后实施。

## 1. 数据模型（迁移 `271_create_checkin_point_tables.sql`）

全部使用新表 + 新文件，不改 `users` 表结构；`users.balance` 仍用现有字段与既有计费体系。

```sql
CREATE TABLE IF NOT EXISTS checkin_point_accounts (
    user_id    BIGINT PRIMARY KEY,
    points     BIGINT NOT NULL DEFAULT 0 CHECK (points >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS checkin_point_ledger (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL,
    delta         BIGINT NOT NULL,              -- 正=获得（签到），负=扣减（兑换）
    balance_after BIGINT NOT NULL,              -- 变动后积分余额
    kind          VARCHAR(16) NOT NULL,         -- checkin | redeem | adjust
    ref           VARCHAR(64) NOT NULL DEFAULT '', -- 签到日期 YYYY-MM-DD / 兑换单号
    amount        NUMERIC(18, 6) NOT NULL DEFAULT 0, -- 兑换时到账余额（其它 kind 为 0）
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS checkin_point_ledger_user_created_idx
    ON checkin_point_ledger (user_id, created_at DESC, id DESC);
-- 同一天签到只允许入账一次（业务防重 + 数据库兜底）
CREATE UNIQUE INDEX IF NOT EXISTS checkin_point_ledger_checkin_day_key
    ON checkin_point_ledger (user_id, ref) WHERE kind = 'checkin';

-- 签到记录保留旧 reward（历史余额奖励），新增 points_awarded 记录新积分奖励
ALTER TABLE checkin_records
    ADD COLUMN IF NOT EXISTS points_awarded INTEGER NOT NULL DEFAULT 0;
```

设计要点：

- 旧签到记录的 `reward` 是已发到余额的历史金额，不动、不回填积分；新签到记录 `reward = 0`、`points_awarded = N`。
- 积分账户不建在 `users` 上，避免改 ent schema 与框架核心表；兑换加余额用现有 `UPDATE users SET balance = balance + $1 WHERE id = $2 AND deleted_at IS NULL`（单条 SQL，事务内）。
- 兑换流水 `ref` 使用后端生成的唯一兑换单号（如 `rdm_<timestamp>_<random>`）；若前端带幂等键，可另建唯一索引或由接口防重（本期简化：单用户行锁串行化 + 前端按钮 loading 防连点）。

## 2. 配置（新设置键 `checkin_points_config`）

不再沿用 `checkin_config` 的余额浮点口径，改用独立设置键，旧配置原样留在库中作为历史（不再参与新签到）：

```json
{
  "daily_points_min": 50,
  "daily_points_max": 100,
  "tiers": [
    { "day": 7, "points": 600, "label_zh": "连续 7 天", "label_en": "7-day streak" },
    { "day": 30, "points": 6000, "label_zh": "连续 30 天", "label_en": "30-day streak" }
  ],
  "exchange": {
    "points_per_unit": 1000,
    "min_redeem_points": 100,
    "step_points": 100
  }
}
```

- 每日基础积分：`daily_points_min`–`daily_points_max` 闭区间内随机取整数（含两端）；默认 `50–100`。若下限=上限则等价于固定每日积分。
- **默认档位不包含第 1 天**（原 `day 1` 档位是为了展示"首次签到"与每日奖励同值；改随机后若保留 day1 固定档位会覆盖第 1 天的随机值，故默认只保留 7 天、30 天；管理员如需可自行加其他档位日，档位日按固定积分不随机）。
- `points_per_unit` 表示「多少积分兑换 1 单位余额」：默认 `1000` 即 1000 积分 = `1.00` 余额（等价于 **100 积分 = 0.10 余额**）。小额示例：`points_per_unit=1000`，兑换 100 积分 → `amount = 100 / 1000 = 0.10`。
- 校验：
  - `daily_points_min`/`daily_points_max` 为 0–100000 整数，且 `min <= max`；
  - `tiers` 1–10 档，day 唯一且 1–3650，`points` 0–10000000 整数，标签中英文必填；
  - `points_per_unit` 1–1000000 整数，且 `points_per_unit % step_points == 0`（保证兑换金额精度可控）；
  - `min_redeem_points` ≥ `step_points`，且为 `step_points` 整数倍；`step_points` 1–100000 且 ≥ 1。
- 旧配置 `checkin_config`（余额口径）不再读取；升级后新默认值生效（若管理员之前自定义过旧奖励，需在后台重新填积分档位；文档注明）。
- 兑换金额计算：`amount = points / points_per_unit`，以 `NUMERIC` 计算避免浮点误差；默认 100 倍数兑换时金额最多两位小数。

## 3. 签到流程（事务）

现有 `checkin_records` 唯一约束 `(user_id, checkin_date)` 继续作为防重核心：

```text
BEGIN
  INSERT INTO checkin_records (user_id, checkin_date, reward, points_awarded)
    VALUES ($user, $date, 0, $points)
    ON CONFLICT (user_id, checkin_date) DO NOTHING
  -- 影响 0 行 → 已签到，回滚/返回 ErrAlreadyCheckedIn
  UPSERT checkin_point_accounts(user_id, points = points + $points, updated_at = now())
    RETURNING points
  INSERT INTO checkin_point_ledger (user_id, delta, balance_after, kind, ref)
    VALUES ($user, $points, $balanceAfter, 'checkin', $date)
COMMIT
```

- 积分值由 `checkInRewardPointsForDay(day, cfg, rng)` 计算：先按连签天数匹配档位，命中档位则用档位固定积分；否则调用随机函数在 `[daily_points_min, daily_points_max]` 闭区间取均匀随机整数（使用 `crypto/rand` 或可注入 `rng func(n int64) int64` 便于单测），结果写入 `checkin_records.points_awarded` 与积分流水 `delta`，重复签到不会重新随机；
- 与现有 `CheckIn` 共用连签/日期计算，`CheckInService` 只替换「插入记录+发奖」这一段的仓储实现；
- 审计 `user.checkin`：`Extra` 记录 `checkin_date`、`streak`、`points_awarded`、`via`（QQ 时还有 openid/group_openid）；
- QQ 签到 `CheckInByBot` 同上，回复文案改用积分值。

## 4. 兑换流程（事务）

接口：`POST /api/v1/check-in/points/redeem`（JWT，登录用户本人），请求 `{"points": 100}`。

```text
校验配置：enabled=true、points >= min_redeem_points、points % step_points == 0
BEGIN
  SELECT points FROM checkin_point_accounts WHERE user_id=$user FOR UPDATE
  -- 不存在或 points < 兑换积分 → 业务错误
  UPDATE checkin_point_accounts SET points = points - $points, updated_at=now()
  UPDATE users SET balance = balance + $amount, updated_at=now()
    WHERE id=$user AND deleted_at IS NULL
    -- 影响 0 行 → 用户不存在/已删，回滚报错
  INSERT INTO checkin_point_ledger (user_id, delta, balance_after, kind, ref, amount)
    VALUES ($user, -$points, $after, 'redeem', $ref, $amount)
COMMIT
```

- 事务内行锁串行化同一用户兑换/签到入账，杜绝并发扣成负数或重复加钱；
- 金额以 `NUMERIC` 传递：服务层用整数运算转换（`points / points_per_unit` 校验整除精度或全用 SQL `$points::numeric / $points_per_unit`）；`amount` 保留 6 位小数，与 `users.balance` 列精度对齐；
- 返回：`{points_deducted, amount_added, points_balance, balance}`（`balance` 取更新后值）；
- 审计：`action=user.points_redeem`，`Extra`: `points`, `amount`, `ref`；
- 兑换只开放网页 JWT，不给 QQ 机器人接口（群里只查询）；
- 限流：沿用登录态接口的通用限流；另可加「单用户同时只能有一笔兑换请求」由行锁自然串行化。

## 5. 接口变更

### 用户端（JWT，签到路由组）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/check-in/status` | 原字段保留；新增 `points` 相关：`points_balance`（积分账户余额）、`points_earned`（新体系累计获得积分）、`points_config`（每日积分/档位/兑换比例/最低/步长）或由单独接口返回配置；`earned` 旧余额字段保留给历史/兼容或改为积分口径（实现时统一） |
| POST | `/api/v1/check-in` | 签到改为返回积分（响应结构与 status 一致，另带本次 `points_awarded`） |
| POST | `/api/v1/check-in/points/redeem` | 兑换积分到余额 |
| GET | `/api/v1/check-in/points/ledger?page=&page_size=` | 积分流水分页（可选，若不做流水页则先返回近 N 条） |
| GET/POST/DELETE | `/api/v1/check-in/qq/*` | 不变；仅 QQ 签到接口回复文案改积分 |

### 管理端（admin settings 组）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET/PUT | `/api/v1/admin/settings/check-in` | 改为积分配置（每日积分、档位积分、兑换比例、最低/步长） |

- 现有 `GET/PUT /api/v1/admin/settings/check-in` 可以保留路径，但请求/响应体改为新 schema（`daily_points`、`tiers[].points`、`exchange`）；前端配置页同步更新；若你希望保留旧接口不破坏其它调用，可新增 `/admin/settings/check-in-points`，待确认。

### QQ 机器人

- 触发词、接口路径、鉴权限流全部不变；
- `签到` 回复改为积分；`查询` 增加 `积分 x` 与 `余额 $x.xx`；`余额` 不变。

## 6. 前端改动

### 用户端 `CheckInView.vue` / `useCheckIn.ts`

- 奖励档位与顶部统计改为积分口径（普通日显示 `每日 50–100 积分随机`，7 天 `600 积分`、30 天 `6000 积分`），不再用 `$` 展示签到奖励；签到成功后 Toast 显示**实际获得的随机积分**（如 `签到成功！获得 +73 积分`）；
- 我的签到卡：显示「当前积分」「累计签到积分」；
- 新增「积分兑换余额」卡片：
  - 显示当前积分余额、兑换比例（如 100 积分 = $0.10）、最低起兑与步长；
  - 输入积分（默认填最小可兑额，支持快捷 100/500/1000）→ 实时显示「预计到账 $x.xx」；
  - 兑换按钮 loading 防连点；成功后 Toast 提示并刷新积分余额与顶部账户余额；
  - 不满足条件（低于最低、非步长倍数、积分不足）按钮禁用/提示；
- 文案中英文双语（`checkin` 命名空间内扩展）；
- 排行榜保持按连续/累计签到天数排名，不改。

### 管理端 `CheckInConfigView.vue`

- 当前「签到奖励配置」页改为：
  - 每日签到积分：随机下限 / 随机上限（50–100，含两端；相等即固定值）
  - 档位列表：连续天数、积分、中文标签、英文标签（上限 10 档；默认 7 天 600 / 30 天 6000，不含第 1 天）
  - 兑换设置：兑换比例（X 积分 = Y 余额，或 points_per_unit）、最低起兑积分、兑换步长
  - 保存校验错误用 `extractApiErrorMessage` Toast 提示
- 提示文案说明：旧余额奖励配置不再使用；改配置只影响之后的新签到/新兑换。

### 审计页

- 维持现有能力；认证方式已有 `QQ Bot` 选项；`操作` 可筛 `user.checkin`、`user.points_redeem`。

## 7. 兼容与迁移

- 旧签到记录（`reward` 余额）原样保留；新签到 `reward=0`、`points_awarded>0`。历史页仍可读旧记录（展示层按记录类型选择积分或金额，或只展示「已签到」状态）。
- 旧 `checkin_config` 不再读取；若服务器曾保存过自定义奖励，升级后后台显示新默认值，管理员需按新口径重新填写一次（文档提示）。
- 迁移只新增表/列，不回填、不改 `users`、`checkin_records` 既有数据，回滚风险低。
- QQ 机器人已有绑定与触发词配置不受影响。

## 8. 测试计划

- 迁移测试：重复执行幂等（`IF NOT EXISTS`）、新列默认值；
- 服务单测：档位积分计算（档位日固定 / 普通日随机区间含端点与期望）、已签到重复、连签中断、积分不足/低于最低/非步长报错、兑换计算（各比例/AMOUNT 精度）、兑换余额同步、旧配置回落默认；随机函数通过注入 rng 做确定性测试；
- 仓储集成测试（可选/若环境允许）：签到并发只入账一次、兑换并发不超扣、流水 balance_after 正确；
- Handler 测试：status 新字段、redeem 鉴权/参数校验/成功响应、admin GET/PUT 新 schema；
- 前端：typecheck、eslint、i18n 完整性、useCheckIn 单测、构建；
- QQ 网关：回复文案更新相关单测（若在服务层拼装则只改服务单测）。

## 8.1 积分流水查询接口（追加）

- 表 `checkin_point_ledger` 在签到（`kind='checkin'`，delta>0）与兑换（`kind='redeem'`，delta<0，`amount` 为到账金额）时写入，含 `balance_after`、`created_at`；唯一索引 `checkin_point_ledger_checkin_day_key` 防重复签到。
- 新增 `GET /api/v1/check-in/points/ledger`，查询参数 `page`（默认 1）、`page_size`（默认 20，钳制 1–100）；返回：
  - `items`：`id/delta/balance_after/kind/ref/amount/created_at`（`created_at` 已转 Asia/Shanghai `YYYY-MM-DD HH:MM:SS`）；
  - `total/page/page_size`；
  - `points_balance`（账户余额）、`points_earned`（`SUM(delta) WHERE kind=checkin`）、`points_redeemed`（`SUM(-delta) WHERE kind=redeem`）。
- 查询按 `created_at DESC, id DESC` 排序，`LIMIT/OFFSET` 参数化；汇总与账户余额分别取，账户不存在返回 0。
- 前端在弹窗内按 `kind` 做当前页筛选（全部/签到获得/兑换消耗）、按日期分组展示；后端不提供服务端筛选（数据量小、仅当前页）。
- 榜单展示数量：后端 `GetLeaderboard` 固定 `Rank(ctx, period, 20)` 只取 Top 20；前端渲染返回条目，自己不在榜时底部单列「我的排名」；副标题提示「仅显示前 20 名」。避免全员榜单随用户数增长无限拉长。

## 9. 风险与对策

| 风险 | 对策 |
|---|---|
| 并发签到/兑换导致重复加分或扣成负数 | 签到唯一约束 + 兑换行锁事务 + `CHECK (points >= 0)` |
| 浮点精度导致余额加减出现小数误差 | 兑换金额全用 `NUMERIC` / 整数运算；`step_points` 保证整除精度 |
| 用户只签到不兑换，积分负债累积 | 积分是内部负债、成本按兑换时确认；后续可加兑换门槛/有效期（本次不做） |
| 旧余额奖励与积分混淆 | 字段分离（reward / points_awarded）、新设置键、文案区分「累计签到积分」 |
| 后台改比例影响已发积分价值 | 比例只影响后续兑换；建议改比例时同步评估存量积分；文档注明 |
