-- 排行榜展示规则配置：独立于系统 settings 与访问配置表，单行表。
-- mask_prefix_length 控制榜单账号脱敏时保留的前缀字符数。

CREATE TABLE IF NOT EXISTS leaderboard_rule_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    mask_prefix_length SMALLINT NOT NULL DEFAULT 3 CHECK (mask_prefix_length BETWEEN 1 AND 10),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by BIGINT
);

INSERT INTO leaderboard_rule_settings (id, mask_prefix_length)
VALUES (1, 3)
ON CONFLICT (id) DO NOTHING;
