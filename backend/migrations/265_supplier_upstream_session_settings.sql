-- 上游登录会话清理提醒阈值配置。
-- 独立于框架通用 settings 表，由供应商模块自己管理；会话总数超过该阈值时页面提示「需清理」。
CREATE TABLE IF NOT EXISTS supplier_upstream_session_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    alert_threshold INTEGER NOT NULL DEFAULT 5 CONstRAINT supplier_upstream_session_settings_threshold_ck CHECK (alert_threshold >= 1 AND alert_threshold <= 1000),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO supplier_upstream_session_settings (id, alert_threshold)
VALUES (1, 5)
ON CONFLICT (id) DO NOTHING;
