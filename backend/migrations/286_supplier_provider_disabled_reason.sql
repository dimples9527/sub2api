-- 记录供应商停用时间及原因，区分手动停用与认证失败自动停用。
-- disabled_reason 非空表示认证失败自动停用，内容为脱敏后的失败原因；
-- disabled_at 非空而 disabled_reason 为空表示手动停用；两者均为空表示历史数据或尚未停用。
ALTER TABLE supplier_providers
    ADD COLUMN IF NOT EXISTS disabled_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ NULL;
