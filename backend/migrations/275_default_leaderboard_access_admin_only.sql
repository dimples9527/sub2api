-- 排行榜可见性默认改为仅管理员可见，仅在仍为未配置过的初始默认状态时切换，
-- 避免覆盖管理员已经保存的可见性配置。

ALTER TABLE leaderboard_access_settings
    ALTER COLUMN mode SET DEFAULT 'admin_only';

UPDATE leaderboard_access_settings
SET mode = 'admin_only',
    updated_at = NOW()
WHERE id = 1
  AND mode = 'all'
  AND user_ids = '[]'::jsonb
  AND updated_by IS NULL;
