-- 分组花费明细同步任务。
--
-- 独立成一个任务而不是并进 supplier_data_sync：
--   usage/dashboard/snapshot-v2 属于重查询且上游有限流，需要单独控制频率；
--   并进全量同步会让数据同步整体被拖慢，且失败会连累其它范围。
--
-- 默认每小时执行：分组花费只按「统计日」返回区间累计，无法按小时拆分，
-- 因此刷新频率的意义是「当天累计值持续修正」，而不是拿到更细粒度。
-- 当天最后一次执行的结果才是当日最终值。
--
-- enabled 沿用已有任务记录的现值（DO UPDATE 里保留 supplier_automation_tasks.enabled），
-- 避免部署这个迁移把用户手动关掉的开关又强行打开。
INSERT INTO supplier_automation_tasks (
    task_code,
    name,
    enabled,
    cron_expression,
    timeout_seconds,
    config_json
) VALUES (
    'supplier_group_cost_sync',
    '供应商分组花费同步',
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
