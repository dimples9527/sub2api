-- 供应商分组花费日明细：承接上游「按分组」的花费拆分，用于上游成本核对页的分组比对。
--
-- 为什么单独建表而不是塞进 supplier_provider_cost_reviews：
--   核对表唯一键是 (provider_id, stat_date)，语义是「供应商维度一行」；
--   分组明细是 (provider_id, stat_date, group_key) 的多行结构，混在一张表会破坏核对表的
--   唯一约束与审批语义。分组数据只作为核对页的明细来源，不参与审批结论。
--
-- 上游口径（实际生效）取 upstream_actual_cost：上游接口的 actual_cost 是乘过分组倍率后的
-- 实际扣费，和本地 usage_logs.actual_cost（用户实际扣费）才是同一量纲；
-- upstream_cost 是标价，只作参考展示。
--
-- local_cost / local_requests 由本地 usage_logs 按「供应商账号 + 本地分组」聚合，
-- 匹配逻辑必须与 GetLocalCostForDay 保持同一套「账号名归一化 + 唯一匹配」约束，
-- 否则分组明细之和会与核对页的供应商级本地成本对不上。
--
-- match_status 取值：
--   matched   —— 该上游分组已映射到本地分组（supplier_provider_groups.local_group_id）
--   unmatched —— 上游有分组花费，但本地没有对应映射，需要人工确认映射关系
--
-- source 取值：
--   upstream —— 本次成功从上游拉取
--   stale    —— 本次拉取失败，保留上一次成功值（绝不写 0 覆盖，避免成本被清零）
CREATE TABLE IF NOT EXISTS supplier_provider_group_cost_daily (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT NOT NULL REFERENCES supplier_providers(id) ON DELETE CASCADE,
    stat_date DATE NOT NULL,
    group_key VARCHAR(255) NOT NULL,
    group_name VARCHAR(255) NOT NULL DEFAULT '',
    upstream_cost NUMERIC(20, 6) NOT NULL DEFAULT 0,
    upstream_actual_cost NUMERIC(20, 6) NOT NULL DEFAULT 0,
    local_group_id BIGINT NULL REFERENCES groups(id) ON DELETE SET NULL,
    local_cost NUMERIC(20, 6) NOT NULL DEFAULT 0,
    local_requests BIGINT NOT NULL DEFAULT 0,
    requests BIGINT NOT NULL DEFAULT 0,
    total_tokens BIGINT NOT NULL DEFAULT 0,
    match_status VARCHAR(32) NOT NULL DEFAULT 'unmatched',
    source VARCHAR(32) NOT NULL DEFAULT 'upstream',
    synced_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_supplier_provider_group_cost_daily UNIQUE (provider_id, stat_date, group_key),
    CONSTRAINT ck_supplier_provider_group_cost_daily_match
        CHECK (match_status IN ('matched', 'unmatched')),
    CONSTRAINT ck_supplier_provider_group_cost_daily_source
        CHECK (source IN ('upstream', 'stale'))
);

CREATE INDEX IF NOT EXISTS idx_supplier_provider_group_cost_daily_provider_date
    ON supplier_provider_group_cost_daily (provider_id, stat_date DESC);
CREATE INDEX IF NOT EXISTS idx_supplier_provider_group_cost_daily_unmatched
    ON supplier_provider_group_cost_daily (stat_date DESC, provider_id)
    WHERE match_status = 'unmatched';
CREATE INDEX IF NOT EXISTS idx_supplier_provider_group_cost_daily_local_group
    ON supplier_provider_group_cost_daily (local_group_id, stat_date DESC)
    WHERE local_group_id IS NOT NULL;

-- 接口汇总口径留档：分组求和替换上游主口径后，原始汇总值（sub2api 的 today_actual_cost）
-- 若不保留，就无法验证「分组之和是否等于汇总」，也无法在分组拉取失败时兜底展示。
-- 该列只读不参与审批，审批结论仍以 upstream_cost 为准。
ALTER TABLE supplier_provider_cost_reviews
    ADD COLUMN IF NOT EXISTS upstream_summary_cost NUMERIC(20, 6) NULL;

ALTER TABLE supplier_provider_cost_review_histories
    ADD COLUMN IF NOT EXISTS upstream_summary_cost NUMERIC(20, 6) NULL;
