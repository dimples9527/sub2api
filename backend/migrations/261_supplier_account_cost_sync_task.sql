-- 账号级成本同步任务。
--
-- 独立于「供应商分组花费同步」：两者虽然都要登录上游，但数据源和失败影响面不同
-- （分组是 snapshot-v2 重查询，这里是 api-keys-usage 轻量批量），
-- 分开后可以按需只跑其中一个，也不会因为分组接口限流把成本数据一起拖停。
--
-- 默认每小时：key 级接口返回的同样是「当天累计」，
-- 刷新频率的意义是让当天的累计值持续收敛到最终值，不是拿到更细粒度。
INSERT INTO supplier_automation_tasks (
    task_code,
    name,
    enabled,
    cron_expression,
    timeout_seconds,
    config_json
) VALUES (
    'supplier_account_cost_sync',
    '供应商账号成本同步',
    TRUE,
    '@every 1h',
    600,
    '{}'::JSONB
) ON CONFLICT (task_code) DO UPDATE SET
    name = EXCLUDED.name,
    enabled = supplier_automation_tasks.enabled,
    cron_expression = CASE
        WHEN supplier_automation_tasks.cron_expression IS NULL OR supplier_automation_tasks.cron_expression = ''
        THEN EXCLUDED.cron_expression
        ELSE supplier_automation_tasks.cron_expression
    END,
    updated_at = NOW();
