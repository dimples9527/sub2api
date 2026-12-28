-- 上游模型降智检测：单条检测结果的软删除（管理员操作，仅对普通用户隐藏）。
--
-- 与迁移 254 的「隐藏分组 / 上游主机」互补：254 按桶批量屏蔽，
-- 本字段面向「某一条检测结果不该给普通用户看」的细粒度处置。
-- 采用软删除而不是物理 DELETE：保留定时批次统计与题目明细的关联完整性，
-- 误删后管理员可以恢复；deleted_by 记录操作者，便于追溯。
-- 普通用户查询列表与详情时统一带 deleted_at IS NULL，管理员看到全量并标注已删除。
ALTER TABLE model_audit_runs
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS deleted_by BIGINT;

CREATE INDEX IF NOT EXISTS idx_model_audit_runs_deleted_at
    ON model_audit_runs (deleted_at) WHERE deleted_at IS NOT NULL;
