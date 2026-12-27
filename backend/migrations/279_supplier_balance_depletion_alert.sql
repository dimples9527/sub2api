-- 供应商余额预警新增「按下降速率预计 X 分钟耗尽」预警。
--
-- 配置按供应商设置观测窗口、预计耗尽分钟和最小下降金额；
-- 事件表补充预计耗尽时间、消耗速率与观测窗口，供事件列表与通知消息展示。
-- 新增 balance_depletion_expected 事件类型，同步放宽事件表与三张通知表的 CHECK 约束。
ALTER TABLE supplier_balance_alert_configs
    ADD COLUMN IF NOT EXISTS depletion_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS depletion_window_seconds INTEGER NOT NULL DEFAULT 1800,
    ADD COLUMN IF NOT EXISTS depletion_minutes INTEGER NOT NULL DEFAULT 60,
    ADD COLUMN IF NOT EXISTS depletion_min_drop NUMERIC(20, 8) NOT NULL DEFAULT 1;

DO $$
BEGIN
    ALTER TABLE supplier_balance_alert_configs
        DROP CONSTRAINT IF EXISTS supplier_balance_alert_configs_depletion_window_ck;
    ALTER TABLE supplier_balance_alert_configs
        ADD CONSTRAINT supplier_balance_alert_configs_depletion_window_ck
        CHECK (depletion_window_seconds BETWEEN 60 AND 86400);

    ALTER TABLE supplier_balance_alert_configs
        DROP CONSTRAINT IF EXISTS supplier_balance_alert_configs_depletion_minutes_ck;
    ALTER TABLE supplier_balance_alert_configs
        ADD CONSTRAINT supplier_balance_alert_configs_depletion_minutes_ck
        CHECK (depletion_minutes BETWEEN 1 AND 10080);

    ALTER TABLE supplier_balance_alert_configs
        DROP CONSTRAINT IF EXISTS supplier_balance_alert_configs_depletion_min_drop_ck;
    ALTER TABLE supplier_balance_alert_configs
        ADD CONSTRAINT supplier_balance_alert_configs_depletion_min_drop_ck
        CHECK (depletion_min_drop >= 0);
END $$;

ALTER TABLE supplier_balance_alert_events
    ADD COLUMN IF NOT EXISTS depletion_eta_minutes NUMERIC(12, 2) NULL,
    ADD COLUMN IF NOT EXISTS burn_rate_per_hour NUMERIC(20, 8) NULL,
    ADD COLUMN IF NOT EXISTS window_seconds INTEGER NULL;

DO $$
BEGIN
    ALTER TABLE supplier_balance_alert_events
        DROP CONSTRAINT IF EXISTS supplier_balance_alert_events_type_ck;
    ALTER TABLE supplier_balance_alert_events
        ADD CONSTRAINT supplier_balance_alert_events_type_ck CHECK (event_type IN (
            'balance_low',
            'balance_recovered',
            'balance_depletion_expected'
        ));
END $$;

ALTER TABLE supplier_notification_subscriptions
    DROP CONSTRAINT IF EXISTS supplier_notification_subscriptions_type_ck;

ALTER TABLE supplier_notification_subscriptions
    ADD CONSTRAINT supplier_notification_subscriptions_type_ck CHECK (event_type IN (
        'balance_low',
        'balance_recovered',
        'cost_overrun',
        'cost_recovered',
        'account_cost_overrun',
        'account_cost_recovered',
        'group_changed',
        'group_account_abnormal',
        'model_degradation_alert',
        'balance_depletion_expected'
    ));

ALTER TABLE supplier_notification_deliveries
    DROP CONSTRAINT IF EXISTS supplier_notification_deliveries_type_ck;

ALTER TABLE supplier_notification_deliveries
    ADD CONSTRAINT supplier_notification_deliveries_type_ck CHECK (event_type IN (
        'balance_low',
        'balance_recovered',
        'cost_overrun',
        'cost_recovered',
        'account_cost_overrun',
        'account_cost_recovered',
        'group_changed',
        'group_account_abnormal',
        'model_degradation_alert',
        'balance_depletion_expected'
    ));

DO $$
BEGIN
    ALTER TABLE supplier_notification_cooldowns
        DROP CONSTRAINT IF EXISTS supplier_notification_cooldowns_type_ck;
    ALTER TABLE supplier_notification_cooldowns
        ADD CONSTRAINT supplier_notification_cooldowns_type_ck CHECK (
            event_type IN (
                'balance_low',
                'balance_recovered',
                'cost_overrun',
                'cost_recovered',
                'account_cost_overrun',
                'account_cost_recovered',
                'group_changed',
                'group_account_abnormal',
                'model_degradation_alert',
                'balance_depletion_expected'
            )
        );
END $$;
