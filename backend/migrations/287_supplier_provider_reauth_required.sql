-- 记录供应商登录会话需要人工恢复的状态。
-- reauth_required=true 表示同步链路不会自动重新登录，需要用户手动刷新 Token 或重新登录；
-- reauth_reason 记录最近一次导致需要重新登录的原因，reauth_required_at 记录标记时间。
ALTER TABLE supplier_providers
    ADD COLUMN IF NOT EXISTS reauth_required BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS reauth_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS reauth_required_at TIMESTAMPTZ NULL;
