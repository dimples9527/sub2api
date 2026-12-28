-- 修复 279 → 280 升级遗留的「假覆盖」：
-- 279 为 supplier_balance_alert_configs 新增 depletion_* 三列时是 NOT NULL DEFAULT（1800 / 60 / 1），
-- 280 只把 depletion_enabled 的 FALSE 转为 NULL，未清理这三列的存量默认值，
-- 导致升级前的供应商行仍带着 窗口 30 分钟 / 预计耗尽 60 分钟 / 最小下降 1 的显式覆盖，
-- 全局默认参数修改后对这些供应商不生效，页面仍显示旧的 30 / 60。
--
-- 仅清理三项参数都恰好等于旧默认值的行，避免覆盖用户真正设置过的单独配置。
UPDATE supplier_balance_alert_configs
SET depletion_window_seconds = NULL,
    depletion_minutes = NULL,
    depletion_min_drop = NULL
WHERE depletion_window_seconds = 1800
  AND depletion_minutes = 60
  AND depletion_min_drop = 1;
