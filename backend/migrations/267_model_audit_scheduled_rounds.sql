-- 定时鹈鹕测试：批次（每轮触发）与失败分类、批次降噪字段。
--
-- model_audit_rounds 记录每次触发的批次：成功 / 部分失败 / 失败 / 执行中，
-- 以及各模型结果汇总；检测记录通过 round_id 归属批次。配置类失败（密钥缺失、
-- 网关未配置等）不再逐模型写结果，只在批次上记一条，并对同配置失败做复用降噪。
CREATE TABLE IF NOT EXISTS model_audit_rounds (
    id              BIGSERIAL PRIMARY KEY,
    schedule_id     BIGINT NOT NULL,
    group_id        BIGINT NOT NULL,
    group_name      TEXT NOT NULL DEFAULT '',
    trigger_type    TEXT NOT NULL DEFAULT 'cron',
    status          TEXT NOT NULL DEFAULT 'running',
    total_models    INTEGER NOT NULL DEFAULT 0,
    success_models  INTEGER NOT NULL DEFAULT 0,
    failed_models   INTEGER NOT NULL DEFAULT 0,
    error_category  TEXT NOT NULL DEFAULT '',
    error_message   TEXT NOT NULL DEFAULT '',
    repeat_count    INTEGER NOT NULL DEFAULT 1,
    last_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    notified_at     TIMESTAMPTZ,
    alerted_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_model_audit_rounds_schedule_created
    ON model_audit_rounds (schedule_id, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_model_audit_rounds_status_created
    ON model_audit_rounds (status, created_at DESC);

-- 检测记录补充批次归属与结构化失败分类（旧记录保持空值，不影响历史墙）。
ALTER TABLE model_audit_runs
    ADD COLUMN IF NOT EXISTS round_id BIGINT,
    ADD COLUMN IF NOT EXISTS failure_category TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_model_audit_runs_round_created
    ON model_audit_runs (round_id, created_at DESC) WHERE round_id IS NOT NULL;
