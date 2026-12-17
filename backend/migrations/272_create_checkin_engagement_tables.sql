-- 签到互动功能：补签记录 + 签到记录扩展（补签标记 / 翻倍倍数）
-- 补签每月次数与唯一性由 (user_id, checkin_date) 唯一约束保证；月份统计在查询时按 checkin_date 归属自然月。

CREATE TABLE IF NOT EXISTS checkin_makeups (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL,
    checkin_date  DATE NOT NULL,
    points_cost   BIGINT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS checkin_makeups_user_date_key
    ON checkin_makeups (user_id, checkin_date);

ALTER TABLE checkin_records
    ADD COLUMN IF NOT EXISTS is_makeup BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS bonus_multiplier NUMERIC(4, 2) NOT NULL DEFAULT 1;
