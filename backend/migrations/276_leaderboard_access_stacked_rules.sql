-- 排行榜可见性改为叠加规则：全局默认开关 + 允许名单 + 禁止名单（禁止优先，管理员始终可见）。

ALTER TABLE leaderboard_access_settings
    ADD COLUMN IF NOT EXISTS default_allowed BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS allow_user_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS deny_user_ids JSONB NOT NULL DEFAULT '[]'::jsonb;

UPDATE leaderboard_access_settings
SET default_allowed = CASE WHEN mode IN ('all', 'blocklist') THEN TRUE ELSE FALSE END,
    allow_user_ids = CASE WHEN mode = 'allowlist' THEN user_ids ELSE '[]'::jsonb END,
    deny_user_ids = CASE WHEN mode = 'blocklist' THEN user_ids ELSE '[]'::jsonb END
WHERE id = 1;

ALTER TABLE leaderboard_access_settings
    DROP COLUMN IF EXISTS mode,
    DROP COLUMN IF EXISTS user_ids;
