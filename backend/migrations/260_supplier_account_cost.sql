-- key 级成本日表：给「供应商上游账号」页的成本对比列 + 账号级超额预警提供唯一数据源。
--
-- 之前这列是打开页面时实时请求上游算出来的，不落库。那样有两个问题：
--   1. 定时预警没有数据可判，只能每检测一次打一次上游；
--   2. 页面看到的数和预警判定的数可能来自不同时刻，同一件事给出两个结论。
-- 落库后两边都读同一份：「统计日 + 上游 key 当日实际扣费 + 本地账号当日实际扣费」。
--
-- local_cost 允许 NULL：账号未匹配到本地账号时本地这一侧是「取不到」，不是「没消费」。
-- 写成 0 会让超额判定直接把整笔上游成本算成超额，把未匹配问题伪装成成本问题。
CREATE TABLE IF NOT EXISTS supplier_provider_account_cost_daily (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT NOT NULL REFERENCES supplier_providers(id) ON DELETE CASCADE,
    account_id BIGINT NOT NULL REFERENCES supplier_provider_accounts(id) ON DELETE CASCADE,
    stat_date DATE NOT NULL,
    upstream_cost NUMERIC(20, 6) NOT NULL DEFAULT 0,
    local_cost NUMERIC(20, 6) NULL,
    synced_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 一个上游账号一天只有一行：重复同步是原地更新，不会堆出多份历史。
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_provider_account_cost_daily
    ON supplier_provider_account_cost_daily(account_id, stat_date);
CREATE INDEX IF NOT EXISTS idx_supplier_provider_account_cost_daily_provider_day
    ON supplier_provider_account_cost_daily(provider_id, stat_date);

-- 账号级成本超额事件。
--
-- 单独建表而不是复用 supplier_cost_alert_events：那张表的「同一供应商同时只有一条 active」
-- 有唯一索引约束，塞进账号级事件会直接撞索引，还得给所有既有查询补 account_id IS NULL 条件，
-- 一处漏掉就会出现「关掉账号预警、供应商级却显示恢复了」的错乱。
CREATE TABLE IF NOT EXISTS supplier_account_cost_alert_events (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT NOT NULL,
    provider_name VARCHAR(120) NOT NULL DEFAULT '',
    -- 不设外键：账号被删后这条历史仍然要能看，账号名冗余存一份用于展示。
    account_id BIGINT NOT NULL,
    account_name VARCHAR(200) NOT NULL DEFAULT '',
    upstream_key VARCHAR(200) NOT NULL DEFAULT '',
    event_type VARCHAR(32) NOT NULL,
    status VARCHAR(16) NOT NULL,
    stat_date DATE NOT NULL,
    upstream_cost NUMERIC(20, 6) NOT NULL,
    local_cost NUMERIC(20, 6) NOT NULL,
    overrun_amount NUMERIC(20, 6) NOT NULL,
    threshold_amount NUMERIC(20, 6) NOT NULL,
    observed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ NULL,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT supplier_account_cost_alert_events_type_ck
        CHECK (event_type IN ('account_cost_overrun', 'account_cost_recovered')),
    CONSTRAINT supplier_account_cost_alert_events_status_ck
        CHECK (status IN ('active', 'resolved'))
);

-- 同一账号同时只允许一条 active 超额事件，靠索引兜住并发重复写入。
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_account_cost_alert_events_active_overrun
    ON supplier_account_cost_alert_events(account_id)
    WHERE event_type = 'account_cost_overrun' AND status = 'active';
CREATE INDEX IF NOT EXISTS idx_supplier_account_cost_alert_events_provider_time
    ON supplier_account_cost_alert_events(provider_id, observed_at DESC);
CREATE INDEX IF NOT EXISTS idx_supplier_account_cost_alert_events_account_time
    ON supplier_account_cost_alert_events(account_id, observed_at DESC);
