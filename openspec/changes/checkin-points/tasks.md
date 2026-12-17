# 实现任务（checkin-points）

> 状态：**已按方案 A 实施完成**（2026-12-16）。实际落点：
> - 迁移 `backend/migrations/271_create_checkin_point_tables.sql`
> - 仓储 `backend/internal/repository/checkin_points_repo.go`（新）+ `checkin_repo.go`（ListRecords 增加 points_awarded、移除旧 InsertWithReward）
> - 配置 `backend/internal/service/checkin_points_config.go`（新，替换旧 `checkin_config.go`）
> - 服务 `backend/internal/service/checkin_points_service.go`（新：随机/兑换/审计）+ `checkin_service.go`（状态与签到改积分、`CheckInByBot` 返回积分）
> - 接口 `backend/internal/handler/checkin_handler.go`（新增 `RedeemPoints`）+ `server/routes/checkin.go`（新增 `POST /points/redeem`），管理端沿用 `/admin/settings/check-in` 新 schema
> - 前端 `api/checkin.ts`、`composables/useCheckIn.ts` + spec、`views/user/CheckInView.vue`、`views/admin/CheckInConfigView.vue`、`CheckInConfigView` 积分配置页共 10 档
> - 未新增 Wire provider；未做独立积分流水页面；QQ 群内不做兑换；旧 `checkin_config` 不再读取，历史记录保留

## 阶段一：后端数据层与配置

| 任务 | 文件 | 说明 |
|---|---|---|
| 迁移 271 | `backend/migrations/271_create_checkin_point_tables.sql` | 新建 `checkin_point_accounts` / `checkin_point_ledger` 及索引；`checkin_records` 加 `points_awarded`（均幂等） |
| 积分仓储 | `backend/internal/repository/checkin_points_repo.go`（新增） | 原生 SQL：事务签到发积分（查/建账户、写流水）、事务兑换（FOR UPDATE 扣积分 + 加 `users.balance` + 写流水）、读积分账户/流水；配 `checkin_points_wiring.go` |
| 积分配置 | `backend/internal/service/checkin_points_config.go`（新增） | `CheckInPointsConfig`（每日随机下限/上限 50–100、档位积分、兑换比例/最低/步长）+ 默认值 + 校验 + `checkin_points_config` 设置读写 |
| 积分服务 | `backend/internal/service/checkin_points_service.go`（新增） | 签到用积分发放（普通日区间随机、档位日固定；衔接现有连签/档位算法，可注入 rng 便于测试）、状态汇总（积分余额/累计积分）、兑换、流水查询 |
| 现有签到服务 | `backend/internal/service/checkin_service.go` | 仅最小改动：签到/查询走积分口径，保留防重、连签、排行榜逻辑与审计 `user.checkin`（`Extra.points_awarded`） |
| 用户接口 | `backend/internal/handler/checkin_handler.go` 或新 handler 文件 | status/check-in 响应加积分字段；`POST /api/v1/check-in/points/redeem`；流水接口（可选） |
| 管理端接口 | 现有 `CheckInHandler.GetConfig/UpdateConfig` 或新方法 | GET/PUT `/api/v1/admin/settings/check-in` 支持积分配置与兑换设置（旧 `checkin_config` 不再读取） |
| QQ 机器人文案 | `backend/internal/service/qq_bot_checkin_service.go` | 签到成功/查询回复改积分口径（带积分余额）；触发词与接口不变 |
| 审计 | 签到审计已有；新增兑换审计 | `user.points_redeem`，`auth_method=jwt`，`extra`: `points`/`amount`/`ref` |

## 阶段二：前端

| 任务 | 文件 | 说明 |
|---|---|---|
| 签到奖励/状态改积分 | `frontend/src/composables/useCheckIn.ts`、`views/user/CheckInView.vue` | 奖励档位/累计改积分展示（普通日"每日 50–100 积分随机"）；新增积分余额展示、兑换余额卡片（输入/快捷倍数、预计到账、确认兑换、刷新余额）；签到成功提示实际抽到的积分 |
| API 类型 | `frontend/src/api/checkin.ts` | status/checkIn 增加积分字段（含本次 `points_awarded`）；新增 `redeemCheckInPoints`（及配置字段 min/max） |
| 管理端配置页 | `frontend/src/views/admin/CheckInConfigView.vue` | 每日随机下限/上限、档位积分/标签、兑换比例、最低起兑、步长；校验错误用 `extractApiErrorMessage` |
| 文案 | `frontend/src/i18n/locales/{zh,en}/checkin.ts`、`admin/checkInConfig.ts` | 积分、兑换相关中英文；`check:i18n` 通过 |
| 其他页面兼容 | 签到排行榜相关组件 | 检查「累计奖励」等字段引用，改为积分或兼容展示 |

## 阶段三：测试与验证

| 任务 | 说明 |
|---|---|
| 服务单测 | 档位积分计算、重复签到、积分不足/最低/步长校验、兑换金额精度、并发（可用 stub 伪并发逻辑检查）、旧配置回落默认 |
| Handler 单测 | status/redeem 鉴权与参数校验、管理端积分配置保存 |
| 迁移测试 | 幂等重跑、列默认值 |
| 前端检查 | eslint、typecheck、`check:i18n`、`useCheckIn` 单测、`pnpm build` |
| 文档 | `deploy/QQ_BOT_CHECKIN_CN.md` / 部署文档中签到文案口径更新；本轮方案文档保留 |

## 已确认（方案 A）

- [x] 兑换方案 A：100 积分 = 0.10 余额，每日 50–100 随机、7 天 600、30 天 6000
- [x] 每日随机 50–100（含两端）、档位日固定不随机
- [x] 管理端接口沿用 `/api/v1/admin/settings/check-in` 改 schema
- [x] 积分流水以弹窗形式展示（签到中心「积分明细」，非独立页面）；流水表 `checkin_point_ledger` 保留并新增查询接口

## 追加：积分流水明细 + 兑换快捷按钮 + 仪表盘入口（2026-12-17）

| 任务 | 文件 | 说明 |
|---|---|---|
| 流水查询接口 | `backend/internal/repository/checkin_points_repo.go`、`service/checkin_points_service.go`、`handler/checkin_handler.go`、`server/routes/checkin.go` | 新增 `GET /api/v1/check-in/points/ledger?page&page_size`，分页（1–100，默认 20）返回流水 + 三项汇总（当前/累计获得/累计兑换）；时间倒序；Asia/Shanghai 时间格式 |
| 兑换快捷按钮 | `frontend/src/views/user/CheckInView.vue` | 兑换卡片按兑换比例生成 100 / 1 单位 / 5 单位 / 10 单位快捷档位（按步长对齐去重），点击填入 |
| 积分明细弹窗 | `frontend/src/api/checkin.ts`、`composables/useCheckIn.ts`、`views/user/CheckInView.vue` | 兑换卡片「积分明细」入口 → 弹窗（三汇总 + 全部/签到获得/兑换消耗筛选 + 按日期分组 + 分页）；Teleport 到 body 且自带 `--ci-*` 兜底变量；兑换成功后若弹窗打开自动刷新 |
| 榜单数量策略 | `frontend/src/composables/useCheckIn.ts`、`views/user/CheckInView.vue` | 后端固定 Top 20（`Rank(..., 20)`），前端只渲染返回条目 + 我的排名置底；榜单副标题追加「仅显示前 20 名」提示，避免数量过多撑爆页面 |
| 仪表盘签到入口 | `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue` | 框架最小接入：仅加 1 个按钮块跳转 `/check-in`，复用已有 Icon 与卡片样式，不改框架通用组件；中英文案各 2 个 key |
| 文案 | `frontend/src/i18n/locales/{zh,en}/{checkin,dashboard}.ts` | 新增 ledger 命名空间、redeem.quickLabel/ledgerLink、leaderboard.limitHint、dashboard.dailyCheckIn* |
- [x] 兑换仅网页端（QQ 群不提供兑换指令）
