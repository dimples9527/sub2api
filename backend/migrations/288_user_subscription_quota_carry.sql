-- 续购结转余额：旧周期未用完的额度累加到新周期可用上限（有效上限 = 限额 + carry）。
-- 主额度窗口的 carry 直到订阅到期才失效；日/周等短周期节流窗口在窗口重置时清零。
ALTER TABLE user_subscriptions
    ADD COLUMN IF NOT EXISTS daily_carry_usd DECIMAL(20, 10) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS weekly_carry_usd DECIMAL(20, 10) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS monthly_carry_usd DECIMAL(20, 10) NOT NULL DEFAULT 0;

COMMENT ON COLUMN user_subscriptions.daily_carry_usd IS '日额度结转余额（USD），有效日上限 = 分组日限额 + 本值';
COMMENT ON COLUMN user_subscriptions.weekly_carry_usd IS '周额度结转余额（USD），有效周上限 = 分组周限额 + 本值';
COMMENT ON COLUMN user_subscriptions.monthly_carry_usd IS '月额度结转余额（USD），有效月上限 = 分组月限额 + 本值';
