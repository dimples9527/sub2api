-- 排行榜页面可见性配置：独立于系统 settings 表，单行表。
-- mode 支持 all（所有登录用户）/ allowlist（仅指定用户）/ blocklist（指定用户除外）/ admin_only（仅管理员）。
-- 管理员始终可见排行榜页面，不受该配置影响。

CREATE TABLE IF NOT EXISTS leaderboard_access_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    mode VARCHAR(32) NOT NULL DEFAULT 'all' CHECK (mode IN ('all', 'allowlist', 'blocklist', 'admin_only')),
    user_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by BIGINT
);

INSERT INTO leaderboard_access_settings (id, mode, user_ids)
VALUES (1, 'all', '[]'::jsonb)
ON CONFLICT (id) DO NOTHING;
