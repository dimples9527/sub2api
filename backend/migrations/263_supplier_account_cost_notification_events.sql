-- 通知订阅与投递的 event_type 白名单原先只覆盖供应商级事件，
-- 新增账号级成本超额/恢复两种类型后，写入订阅会被 CHECK 拒绝（接口表现为 500）。
-- 这里把两张表的 CHECK 一起放宽，保持订阅与投递的取值集合一致。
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
        'group_account_abnormal'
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
        'group_account_abnormal'
    ));
