-- 账号级成本超额阈值：全局默认 + 单个账号覆盖。
--
-- 与供应商级 supplier_cost_alert_settings 分开存：
-- 两者是不同粒度的判据，共用一个设置会互相牵连（改供应商阈值连带改掉每个账号的判定线）。
-- 账号级默认 1 元：单个 key 的日差额通常在小额区间，沿用供应商阈值（往往是几十上百）几乎永远不触发。
CREATE TABLE IF NOT EXISTS supplier_account_cost_alert_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1,
    amount NUMERIC(20, 6) NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT supplier_account_cost_alert_settings_single_row CHECK (id = 1)
);

INSERT INTO supplier_account_cost_alert_settings (id, amount)
VALUES (1, 1)
ON CONFLICT (id) DO NOTHING;

-- 账号覆盖：按上游账号（supplier_provider_accounts.id）挂阈值。
-- 账号被删时覆盖随之清理，避免留下指向已消失账号的孤立配置。
CREATE TABLE IF NOT EXISTS supplier_account_cost_alert_overrides (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES supplier_provider_accounts(id) ON DELETE CASCADE,
    amount NUMERIC(20, 6) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_supplier_account_cost_alert_overrides UNIQUE (account_id)
);

CREATE INDEX IF NOT EXISTS idx_supplier_account_cost_alert_overrides_amount
    ON supplier_account_cost_alert_overrides(amount);
