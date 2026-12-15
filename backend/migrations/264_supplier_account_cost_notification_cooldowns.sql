-- 账号级成本预警通知的冷却表事件白名单补齐。
--
-- 263 只放宽了订阅表与投递表的 event_type CHECK，漏掉了冷却表 supplier_notification_cooldowns。
-- 派发账号级成本预警时会先写冷却表，event_type='account_cost_overrun' 被旧约束拒绝，
-- ClaimCooldown 返回错误后派发循环直接跳过该渠道：超限事件能落库，但投递记录永远不生成，
-- 飞书/邮件通知也就发不出去（错误又被静默丢弃，页面上看不出异常）。
--
-- 这里与订阅/投递两表对齐为同一组事件类型，避免后续新增事件类型再次出现单表遗漏。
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
                'group_account_abnormal'
            )
        );
END $$;
