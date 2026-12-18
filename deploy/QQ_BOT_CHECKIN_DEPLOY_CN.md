# QQ 群签到与余额查询 部署操作流程

> 适用：服务器运行时目录为 `/opt/sub2api/runtime`，使用 Docker Compose 部署，源码由 git 拉取后构建镜像。
> 功能说明与验收细节见同目录 `QQ_BOT_CHECKIN_CN.md`。
>
> **镜像名以服务器实际为准**：当前服务器为 `sub2api-custom:local`（见 `docker images` 与 sub2api 服务的 `image:`）。
> 仓库 `deploy/docker-compose*.yml` 中的 `weishaw/sub2api:latest` 是默认兜底值；当前 compose 已统一改为 `${SUB2API_IMAGE:-weishaw/sub2api:latest}`，在 runtime `.env` 写 `SUB2API_IMAGE=sub2api-custom:local` 即可让 sub2api 与 qq-bot-gateway 共用 `sub2api-custom:local`。
>
> **本服务器实际更新脚本**（源码仓库目录是 `/opt/sub2api/sub2api`，`/opt/sub2api/repo` 只是构建上下文副本）：
> ```bash
> cd /opt/sub2api/sub2api
> git pull
> cd /opt/sub2api
> rm -rf repo
> cp -rf sub2api repo
> # 建议新增：每次从仓库模板同步 runtime compose（含 qq-bot-gateway），不要手改 runtime 的 compose
> cp -f repo/deploy/docker-compose.local.yml runtime/docker-compose.yml
> cd /opt/sub2api/runtime
> docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
> docker system prune -f
> ```
> 若之前更新脚本里没有 `cp -f ... runtime/docker-compose.yml` 这一行，runtime 的 compose 会一直停留在初次部署的旧模板（没有 `qq-bot-gateway`）；也不要手工改 `repo/` 下的文件，下次更新会被 `rm -rf repo` 覆盖。

---

## 一、需要改的配置总览

| 位置 | 是否必改 | 改什么 |
|---|---|---|
| 本地仓库 → 提交推送 → 服务器拉取代码 | 必改 | 本次 QQ 签到/余额/网关/前端/迁移 270 全部代码 |
| `/opt/sub2api/runtime/.env` | 必改 | 追加 `QQBOT_APP_ID`、`QQBOT_APP_SECRET`、`QQBOT_BOT_TOKEN`（其余有默认值） |
| `/opt/sub2api/runtime/docker-compose.yml` | 必改（一次性） | 新增 `qq-bot-gateway` 服务段（image/网络与 sub2api 保持一致） |
| `/opt/sub2api/runtime/docker-compose.build.yml` | 通常不用 | 仅当其中也列了服务时检查；只是构建覆盖则保持不动 |
| QQ 开放平台（q.qq.com） | 必改 | 机器人「开发设置」事件接入方式选 **WebSocket**；已拿到 AppID/AppSecret |
| 测试群（群主手机 QQ） | 必改 | 机器人可获取**全部群消息** + 允许主动发言（不开也只能 `@机器人 签到`） |
| sub2api 管理端「签到管理 → QQ 机器人签到」 | 必改（一次性） | 启用、Bot 调用令牌、群白名单、触发词（默认即可） |
| sub2api `config.yaml` / 手工迁移 / nginx | 不用改 | 迁移 270/271 随服务启动自动执行；网关走容器内网访问 sub2api，不占公网端口 |

---

## 二、部署步骤

### 1. 提交并推送本地代码

本地改动包含一批**新增未跟踪文件**，必须一并提交：

```text
backend/migrations/270_create_checkin_qq_bot_tables.sql
backend/cmd/qq-bot-gateway/
backend/internal/qqbotgateway/
backend/internal/repository/qq_bot_*.go
backend/internal/service/qq_bot_*.go
backend/internal/handler/qq_bot_*.go
backend/internal/server/routes/qq_bot_*.go
deploy/qq-bot-gateway.service
deploy/qq-bot-gateway.env.example
deploy/QQ_BOT_CHECKIN_CN.md
deploy/QQ_BOT_CHECKIN_DEPLOY_CN.md
openspec/changes/qq-bot-checkin/
openspec/changes/checkin-points/（仅方案文档）
frontend/src/views/admin/QQBotCheckInConfigView.vue
```

跟踪文件中的改动：`Dockerfile`、`deploy/docker-compose*.yml`、`deploy/.env.example`、`frontend/src/api/checkin.ts`、`CheckInView.vue`、`AuditLogView.vue`、`AppSidebar.vue`、`router/index.ts`、`locales` 相关文案等。

> 工作区里还有其它任务改动（如 imageGeneration、package.json 等），提交时注意只挑本次相关文件。

服务器拉取最新代码：源码仓库是 `/opt/sub2api/sub2api`；执行更新脚本后会被复制到 `/opt/sub2api/repo` 作为构建上下文。

### 1.1 首次启用网关前的一次性准备

1. 在 `/opt/sub2api/runtime/.env` 增加一行（已有则跳过）：
   ```ini
   SUB2API_IMAGE=sub2api-custom:local
   ```
2. 更新更新脚本：在 `cp -rf sub2api repo` 之后加入：
   ```bash
   cp -f /opt/sub2api/repo/deploy/docker-compose.local.yml /opt/sub2api/runtime/docker-compose.yml
   ```
   （或者只做一次性同步：备份旧文件后执行同样的 `cp`。）

### 2. 修改 `/opt/sub2api/runtime/.env`

在文件末尾追加：

```ini
# QQ 官方机器人网关
QQBOT_APP_ID=1906724726
QQBOT_APP_SECRET=你的AppSecret
QQBOT_BOT_TOKEN=自己生成的32位随机串
QQBOT_API_BASE_URL=http://sub2api:8080
QQBOT_ALLOWED_GROUP_IDS=
QQBOT_LOG_LEVEL=info
```

- 生成令牌：`openssl rand -hex 16`（得到 32 位随机串；后台稍后要填同一个值）。
- `QQBOT_API_BASE_URL` 保持 `http://sub2api:8080`（容器网络内访问，不走公网）。
- 建议执行 `chmod 600 /opt/sub2api/runtime/.env`。

### 3. 修改 `/opt/sub2api/runtime/docker-compose.yml`

在 `services:` 下、与 `sub2api:` 同级加入网关服务：

```yaml
  qq-bot-gateway:
    image: ${SUB2API_IMAGE:-weishaw/sub2api:latest}   # 与 sub2api 服务共用镜像；runtime/.env 设 SUB2API_IMAGE=sub2api-custom:local
    container_name: sub2api-qq-bot-gateway
    restart: unless-stopped
    security_opt:
      - no-new-privileges:true
    entrypoint: ["/app/qq-bot-gateway"]
    depends_on:
      - sub2api
    environment:
      - QQBOT_APP_ID=${QQBOT_APP_ID:-}
      - QQBOT_APP_SECRET=${QQBOT_APP_SECRET:-}
      - QQBOT_API_BASE_URL=${QQBOT_API_BASE_URL:-http://sub2api:8080}
      - QQBOT_BOT_TOKEN=${QQBOT_BOT_TOKEN:-}
      - QQBOT_ALLOWED_GROUP_IDS=${QQBOT_ALLOWED_GROUP_IDS:-}
      - QQBOT_LOG_LEVEL=${QQBOT_LOG_LEVEL:-info}
    networks:
      - sub2api-network             # 与 sub2api 服务使用的网络名一致
```

先确认原文件中 sub2api 的 image 与网络名：

```bash
cd /opt/sub2api/runtime
grep -nE '^  sub2api:|image:|networks:' docker-compose.yml | head -20
docker images | grep sub2api
```

- 建议直接用仓库最新的 `deploy/docker-compose.local.yml` 覆盖 `/opt/sub2api/runtime/docker-compose.yml`（覆盖前先备份），这样网关服务段不会丢；该文件里 sub2api 与 qq-bot-gateway 的 image 都是 `${SUB2API_IMAGE:-weishaw/sub2api:latest}`，在 runtime `.env` 增加一行：
  ```ini
  SUB2API_IMAGE=sub2api-custom:local
  ```
  即可让两个服务都使用本服务器的 `sub2api-custom:local` 镜像（`docker-compose.build.yml` 里的 sub2api 覆盖保持原样即可）。

- `image:` 必须与 sub2api 服务里写的完全一致（本服务器列表显示 `sub2api-custom:local`）；如果你不用变量而是手写镜像名，两处都写成 `sub2api-custom:local`。
- `networks:` 必须与 sub2api 服务所在的网络一致；如果原 sub2api 服务没有写 `networks:`（使用默认网络），网关的 `networks:` 整段也删除，两边留在默认网络即可。

### 4. 更新并重建容器

按上面的更新脚本执行即可，其中 `docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build` 会通过 `docker-compose.build.yml` 用 `/opt/sub2api/repo` 的源码构建 `sub2api-custom:local` 并启动所有服务（含 `qq-bot-gateway`）。
**必须 `up -d`；`docker compose restart` 不会加载 `.env` 新变量**。

如需单独验证新镜像里的网关二进制（可选）：

```bash
docker run --rm --entrypoint sh sub2api-custom:local -c 'ls -l /app/qq-bot-gateway'
```

到运行时目录重建启动（**必须 `up -d`；`docker compose restart` 不会加载 `.env` 新变量**）：

```bash
cd /opt/sub2api/runtime
docker compose -f docker-compose.yml -f docker-compose.build.yml up -d --build
```

- sub2api 启动时自动执行迁移 `270_create_checkin_qq_bot_tables.sql`、`271_create_checkin_point_tables.sql`，无需手工建表。
- 检查：

```bash
docker compose ps
docker compose logs --tail=50 sub2api
docker compose logs -f qq-bot-gateway
```

网关日志出现 `qq bot gateway 已连接 QQ WebSocket` 即成功，QQ 开放平台机器人状态变为在线。
若日志提示「未配置，进入待命状态」：检查 `.env` 的 QQBOT_* 是否齐全，改完再 `docker compose up -d`。

### 5. 获取 `group_openid`

在测试群发送 `签到`（或 `@机器人 签到`）。后台还未启用时会话被拒，网关日志会打印：

```text
调用 sub2api 机器人接口失败 ... group_openid=XXXXXX ... error="sub2api HTTP 403"
```

复制 `group_openid`。
若网关日志完全没有输出：检查机器人是否在群、群主是否开启「获取全部信息」、网关是否在线。

### 6. 管理端一次性配置

登录 sub2api 管理端 → 左侧 **签到管理 → QQ 机器人签到**（`/admin/qq-bot-checkin`）：

| 字段 | 填写值 |
|---|---|
| 启用 QQ 机器人签到 | 打开 |
| 机器人调用令牌 | 与 `.env` 的 `QQBOT_BOT_TOKEN` 完全一致 |
| 群白名单 | 第 5 步获取的 `group_openid`（每行一个） |
| 触发词配置 | 默认即可：签到=`签到`；状态=`查询,我的签到`；余额=`余额,查询余额`；解绑=`解绑`；绑定引导=`绑定,怎么绑定,绑定教程`；绑定前缀=`绑定` |
| 回复文案模板 | 默认即可；13 项模板支持 `{prefix}`/`{points}`/`{streak}`/`{next_hint}` 等占位符，单项 ≤500 字，留空保存回退默认，保存后立即生效 |
| 冷却 / 每分钟上限 / 绑定码有效期 | 默认 3 秒 / 20 次 / 10 分钟，按需调整 |

点击「保存 QQ 机器人配置」。触发词保存后约 30 秒内网关自动拉取生效，无需重启。

### 7. 验收联调

1. 群内发 `签到` 或 `绑定` → 回复 4 步绑定教程；
2. 网页登录 sub2api → 签到中心 →「QQ 群签到」→ 生成 6 位绑定码；
3. 群内发 `绑定 123456` → `【脱敏账号】绑定成功！之后在群里发送「签到」即可自动签到`（前缀优先脱敏用户名、其次脱敏邮箱）；
4. 群内发 `签到` → 返回签到奖励/连签/累计/下一档；再发提示今天已签；
5. 群内发 `查询` → 状态 + 余额；发 `余额` → `【脱敏账号】当前账户余额：$x.xx`；发 `解绑` → `【脱敏账号】已解绑，之后不再自动签到`；
6. 管理端「操作日志」→ 认证方式选 **QQ Bot** → 可看到 `user.checkin` / `user.qq_bind` / `user.qq_unbind`（详情含 `openid`、`group_openid`）。

---

## 三、常见问题

- **后台看不到「QQ 机器人签到」菜单**：前端未重新构建/浏览器缓存；它在左侧「签到管理」目录下，路由 `/admin/qq-bot-checkin`。
- **群里普通「签到」无反应，但 `@机器人 签到` 可以**：群主未把「可获取群聊消息范围」设为「获取全部信息」。
- **改了 `.env` 不生效**：只 `restart` 了容器，需要 `docker compose up -d` 重建。
- **限流/冷却为单实例内存实现**：只运行一个网关与一个 sub2api 实例；不要多副本共享同一机器人。
- **修改触发词**：保存后等待约 30 秒；绑定引导文案会跟随绑定前缀自动生成。
- **修改回复文案模板**：保存即生效（无需等待网关）；某字段留空保存会回退为默认文案。
