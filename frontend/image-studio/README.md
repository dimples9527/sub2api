# 图像工坊（image-studio）

本目录是站点“图像工坊”页面的独立静态子应用，源码迁移自开源项目 [tobenot/openai-image-webui](https://github.com/tobenot/openai-image-webui)（MIT License，许可见 `LICENSE`）。

## 相对上游的本地改动

- 构建配置改为子路径 `/image-studio/`，入口文件为 `studio.html`（避免 Go 内嵌静态服务将 `index.html` 重定向到目录回退到主站入口），产物输出到 `../public/image-studio`，由主站前端统一托管与内嵌。
- API Base URL 默认值为本站同源 `/v1`，仍可在设置面板手动修改并保存。
- 移除顶部 GitHub 外链与第三方服务商预设（LaoZhang / OpenAI 官方），改为提示默认中转地址。
- 移除 Service Worker 注册与 GitHub Pages 相关静态文件，标题与文案按站点“图像工坊”调整。

## 构建

由主站 `frontend/package.json` 的 `pnpm run build` 串联执行，也可单独执行：

```bash
pnpm --dir image-studio install --frozen-lockfile
pnpm --dir image-studio build
```

数据存储与功能说明见仓库文档 `docs/design/2026-12-16-图像工坊迁移openai-image-webui需求分析与开发计划.md`。
