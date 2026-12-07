-- 上游模型降智检测：记录本次检测实际使用的输出上限（token，含推理 token）。
--
-- 为什么要单独存这一列：输出上限此前是按协议写死的（messages 固定 8192，
-- chat / responses 固定 16000），而 Anthropic 各代模型的上限并不一致 ——
-- 老 haiku / claude-2 / claude-3 只能收 8192，新一代 opus / sonnet 能到 32k 以上。
-- 写死 8192 的后果是 opus 这类模型在生成题中途撞顶，整题只剩「未响应」（生产实测
-- claude-opus-5-5 在 98s 被截断）。因此改成「按协议与模型分档 + 每轮可覆盖」。
--
-- 不存这一列的话：
--   1) 历史记录里看不出「这一轮的上限是多少」，同一模型两次一次成功一次截断时无法归因；
--   2) 用户调高上限后复测，页面上分不清两条记录的差异来自上限还是模型本身。
--
-- 默认 0 = 本列落地之前的历史行：它们当时用的是写死的上限（messages 8192、
-- chat / responses 16000），但那不是「用户没指定」，而是「当时还没有这个开关」。
-- 新记录一律落解析后的确定值（见 modelDegradationEffectiveMaxOutputTokens），
-- 所以 0 只会出现在历史行上，展示层按「未记录」处理即可 —— 该列不参与任何判定。
ALTER TABLE model_audit_runs
    ADD COLUMN IF NOT EXISTS max_output_tokens INTEGER NOT NULL DEFAULT 0;
