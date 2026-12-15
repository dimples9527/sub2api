-- 新增「定时鹈鹕测试告警」通知事件（model_degradation_alert）。
--
-- 该事件属于分组维度（没有供应商），复用供应商通知渠道、分组订阅与投递记录；
-- 订阅 / 投递 / 冷却约束统一补齐事件类型，避免单表遗漏导致派发被 CHECK 拒绝。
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
        'model_degradation_alert'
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
        'model_degradation_alert'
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
                'model_degradation_alert'
            )
        );
END $$;

DO $$
BEGIN
    ALTER TABLE supplier_group_notification_cooldowns
        DROP CONSTRAINT IF EXISTS supplier_group_notification_cooldowns_type_ck;
    ALTER TABLE supplier_group_notification_cooldowns
        ADD CONSTRAINT supplier_group_notification_cooldowns_type_ck CHECK (
            event_type IN ('group_account_abnormal', 'model_degradation_alert')
        );
END $$;
