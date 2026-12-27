-- 供应商余额预计耗尽预警：新增全局总开关与默认参数，供应商级改为可空覆盖。
--
-- 全局设置默认关闭，避免升级后未经确认就对所有供应商发出预警；
-- 总开关关闭时所有供应商均不触发，开启后按「供应商覆盖值 ?? 全局值」计算生效值。
-- 存量 depletion_enabled = FALSE 转为 NULL（跟随全局），TRUE 保留为强制启用。
CREATE TABLE IF NOT EXISTS supplier_balance_depletion_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    window_seconds INTEGER NOT NULL DEFAULT 1800,
    depletion_minutes INTEGER NOT NULL DEFAULT 60,
    min_drop NUMERIC(20, 8) NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT supplier_balance_depletion_settings_single_row CHECK (id = 1),
    CONSTRAINT supplier_balance_depletion_settings_window_ck CHECK (window_seconds BETWEEN 60 AND 86400),
    CONSTRAINT supplier_balance_depletion_settings_minutes_ck CHECK (depletion_minutes BETWEEN 1 AND 10080),
    CONSTRAINT supplier_balance_depletion_settings_min_drop_ck CHECK (min_drop >= 0)
);

INSERT INTO supplier_balance_depletion_settings (id, enabled, window_seconds, depletion_minutes, min_drop)
VALUES (1, FALSE, 1800, 60, 1)
ON CONFLICT (id) DO NOTHING;

ALTER TABLE supplier_balance_alert_configs
    ALTER COLUMN depletion_enabled DROP NOT NULL,
    ALTER COLUMN depletion_window_seconds DROP NOT NULL,
    ALTER COLUMN depletion_minutes DROP NOT NULL,
    ALTER COLUMN depletion_min_drop DROP NOT NULL;

UPDATE supplier_balance_alert_configs
SET depletion_enabled = NULL
WHERE depletion_enabled = FALSE;
