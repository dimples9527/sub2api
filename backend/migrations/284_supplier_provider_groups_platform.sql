-- 保存上游供应商分组返回的平台信息（对应 sub2api /api/v1/groups/available 的 platform 字段）。
-- 上游未返回平台时为空字符串，同步不会覆盖已有值。
ALTER TABLE supplier_provider_groups
    ADD COLUMN IF NOT EXISTS platform VARCHAR(64) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_supplier_provider_groups_platform
    ON supplier_provider_groups (platform) WHERE platform <> '';
