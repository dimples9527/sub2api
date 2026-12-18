# QQ 群签到（官方机器人）部署与联调

本文档说明如何把「QQ 群内发送签到 / 余额 / 查询等」接到 sub2api 签到中心。
功能由两部分组成：

- **sub2api**：数据库迁移 270、机器人最小权限接口、用户端 QQ 绑定、管理端配置；
- **qq-bot-gateway**：独立网关，连接 QQ 开放平台 WebSocket，把群消息按动作转发给 sub2api。

两项都已随仓库代码准备完毕，服务器重新构建并重启即可。

---

## 一、一次性准备（QQ 开放平台）

1. 在 QQ 开放平台（q.qq.com）创建机器人，记下 **AppID**、**AppSecret**（AppSecret 一般只显示一次）。
2. 机器人「开发设置」→「事件订阅与回调地址」→ 接入方式选择 **WebSocket**。
3. 把机器人拉进测试群；由群主在最新版手机 QQ 的群成员列表点开机器人：
   - 「可获取群聊消息范围」设为 **获取全部信息**；
   - 开启「允许机器人在群聊内主动发言」。
   （不开全量消息时，只能 `@机器人 签到` 触发。）
4. 生成一个网关调用令牌（示例）：`openssl rand -hex 16`（32 位，≥16 位即可）。

---

## 二、Docker Compose 部署（推荐）

仓库根目录 `Dockerfile` 已同时构建 `/app/qq-bot-gateway`，`deploy/docker-compose.yml`、
`deploy/docker-compose.local.yml`、`deploy/docker-compose.standalone.yml` 均已包含
`qq-bot-gateway` 服务（未配置时容器待命，不影响其它服务）。

1. 在服务器的 `deploy/.env` 中填写（模板见 `deploy/.env.example` 末尾）：

   ```ini
   QQBOT_APP_ID=你的AppID
   QQBOT_APP_SECRET=你的AppSecret
   QQBOT_BOT_TOKEN=上面的网关调用令牌
   # 其余 QQBOT_API_BASE_URL=http://sub2api:8080 等保持默认即可
   ```

2. 重新构建镜像并重启（以你们实际使用的 compose 文件为准）：

   ```bash
   docker build -t sub2api-custom:local .   # 以你们实际镜像 tag 为准，必须与 sub2api 服务 image 一致
   docker compose -f docker-compose.yml up -d   # local / standalone 同理
   ```

   - 镜像 tag 不要照抄文档/仓库 compose 的 `weishaw/sub2api:latest`；以服务器 `docker images` 与 sub2api 服务的 `image:` 为准（当前为 `sub2api-custom:local`）。

   - 如果服务器上的 compose 文件是旧副本，把仓库 `deploy/docker-compose*.yml` 里的
     `qq-bot-gateway` 服务整段同步过去再执行。
   - 只广播单个容器时也可以手动起网关，见下方「二进制 / systemd 部署」的环境变量。

3. 查看网关日志，出现 `qq bot gateway 已连接 QQ WebSocket` 即连接成功：

   ```bash
   docker compose -f docker-compose.yml logs -f qq-bot-gateway
   ```

   > 此时 QQ 开放平台机器人状态会变为「在线」。未填 QQBOT_* 时日志会提示
   > 「未配置，进入待命状态」，补齐 `.env` 后重新 `up -d` 即可。

4. sub2api 启动时自动执行迁移 `270_create_checkin_qq_bot_tables.sql`
   （新增 `checkin_qq_bindings`、`checkin_qq_bind_codes`），无需手工建表。

---

## 三、二进制 / systemd 部署

适用于服务器直接跑二进制的场景（不使用仓库自带 compose）：

```bash
# 1) 按你们现有方式重新编译并重启 sub2api（包含新迁移与前端）：
#    cd frontend && pnpm run build
#    cd ../backend && go build -o ... ./cmd/server && 重启 sub2api

# 2) 构建网关
cd backend
go build -trimpath -o /opt/qq-bot-gateway/qq-bot-gateway ./cmd/qq-bot-gateway

# 3) 环境变量文件（权限 600）
mkdir -p /etc/sub2api /opt/qq-bot-gateway
cp deploy/qq-bot-gateway.env.example /etc/sub2api/qq-bot-gateway.env   # 按模板改真实值
chmod 600 /etc/sub2api/qq-bot-gateway.env

# 4) 安装 systemd 单元并启动
cp deploy/qq-bot-gateway.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now qq-bot-gateway
journalctl -u qq-bot-gateway -f
```

网关与 sub2api 不在同一台机器时，把 `QQBOT_API_BASE_URL` 改成 sub2api 可达的内网/公网地址。
若 sub2api 前面有反向代理且开启了 HTTPS，也可以直接写对应的 http/https 地址。

---

## 四、sub2api 后台一次性配置

1. 管理员登录 sub2api → 左侧「签到管理」目录 → **QQ 机器人签到** 页面（`/admin/qq-bot-checkin`）：
   - **启用 QQ 机器人签到**：打开；
   - **机器人调用令牌**：填与 `QQBOT_BOT_TOKEN` 完全相同的值；
   - **群白名单**：填 `group_openid`（下一节获取），一行一个；
   - 冷却 3 秒、每分钟上限 20、绑定码有效期 10 分钟（按需调整）；
   - **触发词配置**：签到/状态查询/余额查询/解绑触发词、**绑定引导触发词**（逗号分隔）与绑定前缀；默认分别为
     `签到`、`查询,我的签到`、`余额,查询余额`、`解绑`、`绑定,怎么绑定,绑定教程`、`绑定`。保存后约 30 秒内网关自动拉取生效，
     无需重启或改代码；绑定引导文案会按配置的绑定前缀自动生成；
   - **回复文案模板**：13 项群回复文案（未绑定引导、绑定成功/无效/冲突、签到成功/已签、状态、余额、解绑、档位提示等），默认即可；
     支持 `{prefix}`、`{checkin_trigger}`、`{points}`、`{streak}`、`{points_earned}`、`{month_points}`、`{total_days}`、`{month_days}`、`{days_to_next}`、`{next_points}`、`{next_hint}`、`{points_balance}`、`{balance}`、`{state}` 占位符，单项 ≤500 字、留空保存回退默认文案；保存后立即生效（无需等网关）；
   - 点击「保存 QQ 机器人配置」。
2. 令牌在后台保存后不会明文回显（仅显示已设置）；留空保存表示保持原值。
3. 触发词规则：群消息先归一化（去掉 @ 占位、首尾空白、句尾标点），再与配置的触发词**精确匹配**；
   状态/余额/解绑触发词留空表示停用该指令；绑定前缀后跟绑定码（如 `绑定 123456`）。

### 获取 group_openid

后台白名单为空时不会响应任何群。在网关与 sub2api 都已启动、机器人已进测试群的前提下：

1. 在测试群发送 `签到`（或 `@机器人 签到`）；
2. 网关日志会打印一条转发失败/被拒记录，带 `group_openid=xxxxx`（如 `sub2api HTTP 403`）；
3. 复制该值填进后台「群白名单」并保存。

如果群内发消息后网关日志完全没有动静：确认机器人确实在群里、群主已开「获取全部信息」、
网关已连上 QQ WebSocket。

---

## 五、联调验收

1. 群内发送 `签到`（或 `绑定` 等）→ 未绑定时应回复绑定步骤：
   `该 QQ 尚未绑定账号。绑定步骤：1）打开 sub2api 网页并登录；2）进入「签到中心」→「QQ 群签到」；3）点击「生成绑定码」；4）在本群发送「绑定 你的6位绑定码」（例如：绑定 123456）。`
2. 网页登录 sub2api → 签到中心 → 「我的签到」卡片底部的 **QQ 群签到** → 点「生成绑定码」，
   得到 6 位码（10 分钟内有效、仅可用一次）。
3. 群内发送 `绑定 123456` → 回复 `【zh****un】绑定成功！之后在群里发送「签到」即可自动签到`（`【】`内为绑定账号的脱敏用户名或脱敏邮箱）。
4. 群内发送 `签到` → 回复签到成功、实际获得的积分（每日 50–100 随机）、连签天数、累计积分与下一档积分；再发一次提示今天已签。
5. 群内发送 `查询`（或 `我的签到`）→ 今日状态 + 连签 + 累计 + 本月 + 下一档积分 + 积分余额 + 余额；
   发送 `余额`（或 `查询余额`）→ 当前账户余额。
6. 网页签到中心 →「积分兑换余额」卡片：输入 100 的整数倍积分（至少 100，默认 1000 积分 = 1.00 余额，即 100 积分 = $0.10）→ 确认兑换 → 账户余额增加、积分扣减。
6. 群内发送 `解绑` 或网页点「解除绑定」→ 再发 `签到` 回到未绑定提示。

> 已绑定用户的回复统一带 `【脱敏账号】` 前缀（优先脱敏用户名，其次脱敏邮箱，都没有则为「用户 ID」）；未绑定引导不带前缀。
> 签到积分规则：每日普通日 50–100 积分随机（后台可配区间），连续 7 天固定 600 积分、30 天固定 6000 积分；
> 1000 积分 = 余额 1.00（100 积分 = 0.10），最低兑换 100、步长 100；后台「签到管理 → 签到配置」可改。
> 管理端「操作日志」认证方式可选 QQ Bot 查看 `user.checkin` / `user.qq_bind` / `user.qq_unbind` / `user.points_redeem`。

---

## 六、说明与排障

- **安全**：网关令牌、AppSecret 只放 `.env` / 环境文件（权限 600），不要提交到仓库或发群；
  机器人接口不接收 `user_id`、严格 JSON、请求体上限 4KB、只返回回复文案，余额接口只读。
- **限流**：面板 IP 限流 + 服务内按 openid 冷却（默认 3 秒）+ 每分钟配额（默认 20 次）+
  `event_id` 去重；超限静默忽略。单实例内存实现，请勿同时运行多个网关/多副本 sub2api 共享同一机器人。
- **修改配置生效**：后台保存的配置立即生效；网关环境变量改动后需要 `docker compose up -d`
  （或 `systemctl restart qq-bot-gateway`）重建容器/重启进程。
- **连接失败排查**：核对 AppID / AppSecret；确认开放平台接入方式已是 WebSocket；确认服务器能出站访问
  `api.sgroup.qq.com` 与 `bots.qq.com`。
- **后台看不到「QQ 机器人签到」菜单**：确认已重新构建并重启 sub2api（前端与后端），浏览器强刷；它在左侧「签到管理」目录下，路由 `/admin/qq-bot-checkin`。
