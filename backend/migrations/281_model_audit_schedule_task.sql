-- 上游模型降智检测：定时测试配置支持从默认题库选择题库题目。
--
-- task_type / task_key 对应 model_audit_task_presets 的题型与题目标识。
-- 留空表示沿用旧行为（题库里排序最靠前的预制生成题），
-- 因此存量定时配置升级后无需改动即可保持原有题目。
ALTER TABLE model_audit_schedules
    ADD COLUMN IF NOT EXISTS task_type TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS task_key TEXT NOT NULL DEFAULT '';
