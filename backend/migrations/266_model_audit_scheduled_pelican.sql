-- 上游模型降智检测：定时鹈鹕测试配置表，以及检测记录的定时来源与审核字段。
--
-- 每个平台分组最多一条配置（group_id 唯一），各自配置 cron、模型列表与检测参数；
-- 定时任务只跑预制生成题（鹈鹕骑自行车）。定时轮次的结果先落为待审核，
-- 审核通过后才在现有检测历史墙展示；待审核结果同样参与既有历史自动清理。
--
-- 配置表不保存密钥明文：运行时按「创建人名下、绑定该分组、名称等于分组名、
-- 状态为 active 且未删除」的密钥动态查找（存在多条取最新一条）。
CREATE TABLE IF NOT EXISTS model_audit_schedules (
    id                     BIGSERIAL PRIMARY KEY,
    group_id               BIGINT NOT NULL,
    group_name             TEXT NOT NULL DEFAULT '',
    enabled                BOOLEAN NOT NULL DEFAULT TRUE,
    cron_expr              TEXT NOT NULL,
    model_ids              JSONB NOT NULL DEFAULT '[]'::jsonb,
    protocol               TEXT NOT NULL DEFAULT 'chat_completions',
    reasoning_effort       TEXT NOT NULL DEFAULT '',
    render_timeout_seconds INTEGER NOT NULL DEFAULT 900,
    max_output_tokens      INTEGER NOT NULL DEFAULT 0,
    scene                  TEXT NOT NULL DEFAULT '',
    last_status            TEXT NOT NULL DEFAULT '',
    last_message           TEXT NOT NULL DEFAULT '',
    last_run_at            TIMESTAMPTZ,
    next_run_at            TIMESTAMPTZ,
    created_by             BIGINT NOT NULL,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_model_audit_schedules_group UNIQUE (group_id)
);

CREATE INDEX IF NOT EXISTS idx_model_audit_schedules_due
    ON model_audit_schedules (next_run_at) WHERE enabled = TRUE;

-- 存量手动检测记录全部视为 manual + approved，不影响现有历史墙。
-- 定时轮次写入 trigger_source='scheduled'、review_status='pending'。
-- schedule_id 不设外键：删除定时配置后历史结果仍要保留（按 group_name 快照展示）。
ALTER TABLE model_audit_runs
    ADD COLUMN IF NOT EXISTS trigger_source TEXT NOT NULL DEFAULT 'manual',
    ADD COLUMN IF NOT EXISTS schedule_id BIGINT,
    ADD COLUMN IF NOT EXISTS review_status TEXT NOT NULL DEFAULT 'approved',
    ADD COLUMN IF NOT EXISTS reviewed_by BIGINT,
    ADD COLUMN IF NOT EXISTS reviewed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS review_note TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_model_audit_runs_schedule_created
    ON model_audit_runs (schedule_id, created_at DESC) WHERE schedule_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_model_audit_runs_scheduled_review
    ON model_audit_runs (review_status, created_at DESC) WHERE trigger_source = 'scheduled';
