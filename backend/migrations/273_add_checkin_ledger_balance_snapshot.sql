-- 积分兑换流水补充到账前后的余额快照，便于用户在积分明细中查看每笔兑换的余额变化。
-- 默认 0 表示历史数据没有记录快照；前端仅在到账后余额大于 0 时展示前后余额。

ALTER TABLE checkin_point_ledger
    ADD COLUMN IF NOT EXISTS balance_before_amount NUMERIC(18, 6) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS balance_after_amount NUMERIC(18, 6) NOT NULL DEFAULT 0;
