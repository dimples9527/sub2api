-- 本地分组健康时刻表：把「某个 5 分钟桶里，该分组当时开启调度的账号各自是什么健康结论」落到实处。
--
-- 背景：本地分组监控页的可用率趋势此前是每次请求现算的 —— 读 supplier_automation_runs 里
-- 的 JSONB 明细，再按「当前」的账号可调度状态、账号分组关系过滤。这带来三个问题：
--   1) 换号后历史柱子会被重算，看不到「当时是谁在跑」；
--   2) 账号移出分组后，它过去的历史直接消失（明细里没有 group_id）；
--   3) 时间桶按 now 均分，每次刷新窗口整体平移，同一时刻可能落到相邻桶。
-- 本表把这些事实在写入时定格：分组、账号名、状态、耗时都按写入当时落库，之后不再随调度
-- 或分组关系变化；bucket_at 在写入时已对齐到 5 分钟，读取时按绝对时间聚合，柱子不会再漂。
--
-- 刻意不建外键：分组会被删除、账号会被改名或移出分组，历史必须保留当时的语义。
-- 也刻意不存 monitor（上游监控采样）：本地分组可用率只认账号健康守护，source 字段留给将来扩展。
CREATE TABLE IF NOT EXISTS supplier_group_health_timeline (
    group_id     BIGINT       NOT NULL,
    bucket_at    TIMESTAMPTZ  NOT NULL,
    account_id   BIGINT       NOT NULL,
    account_name VARCHAR(200) NOT NULL DEFAULT '',
    status       VARCHAR(32)  NOT NULL CHECK (status IN ('healthy', 'slow', 'failed', 'unavailable')),
    latency_ms   BIGINT       NOT NULL DEFAULT 0,
    source       VARCHAR(32)  NOT NULL DEFAULT 'health_guard',
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (group_id, bucket_at, account_id)
);

-- 保留期清理按 bucket_at 范围删除，与主键前缀（group_id）无关，单独建索引。
CREATE INDEX IF NOT EXISTS idx_supplier_group_health_timeline_bucket_at
    ON supplier_group_health_timeline (bucket_at);
