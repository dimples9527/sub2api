-- 签到中心：用户每日签到记录。
--
-- 每个用户每天最多签到一次，由 (user_id, checkin_date) 唯一约束保证；
-- 签到奖励在写入记录的同一事务内计入用户余额，避免重复发奖。
CREATE TABLE IF NOT EXISTS checkin_records (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL,
    checkin_date DATE NOT NULL,
    reward       NUMERIC(10, 2) NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS checkin_records_user_date_key
    ON checkin_records (user_id, checkin_date);

CREATE INDEX IF NOT EXISTS checkin_records_date_idx
    ON checkin_records (checkin_date DESC);
