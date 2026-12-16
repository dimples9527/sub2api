-- 签到奖励改积分：积分账户、积分流水、签到记录积分列。
-- 旧签到记录的 reward（余额奖励）保留不动；新签到 reward=0、points_awarded>0。
-- 不修改 users 表结构；积分兑换余额时仍更新现有 users.balance。

CREATE TABLE IF NOT EXISTS checkin_point_accounts (
    user_id    BIGINT PRIMARY KEY,
    points     BIGINT NOT NULL DEFAULT 0 CHECK (points >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS checkin_point_ledger (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL,
    delta         BIGINT NOT NULL,
    balance_after BIGINT NOT NULL,
    kind          VARCHAR(16) NOT NULL,
    ref           VARCHAR(64) NOT NULL DEFAULT '',
    amount        NUMERIC(18, 6) NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS checkin_point_ledger_user_created_idx
    ON checkin_point_ledger (user_id, created_at DESC, id DESC);

-- 同一用户同一天签到积分只入账一次（业务防重 + 数据库兜底）
CREATE UNIQUE INDEX IF NOT EXISTS checkin_point_ledger_checkin_day_key
    ON checkin_point_ledger (user_id, ref) WHERE kind = 'checkin';

ALTER TABLE checkin_records
    ADD COLUMN IF NOT EXISTS points_awarded INTEGER NOT NULL DEFAULT 0;
