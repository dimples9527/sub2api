-- 上游模型降智检测：可维护的预制题库。
--
-- 逻辑题（唯一数字答案）与生成题（题面模板 + 场景池）从代码常量迁到表中，
-- 管理端可增删改；表为空时服务端回退内置默认，保证老库与单测仍可用。
-- 这里把当前内置默认值落库，保证升级后管理端一打开就能看到并编辑现有题目。
CREATE TABLE IF NOT EXISTS model_audit_task_presets (
    id         BIGSERIAL PRIMARY KEY,
    -- logic | render
    task_type  TEXT        NOT NULL,
    task_key   TEXT        NOT NULL,
    title      TEXT        NOT NULL,
    prompt     TEXT        NOT NULL,
    expected   TEXT        NOT NULL DEFAULT '',
    scenes     JSONB       NOT NULL DEFAULT '[]'::jsonb,
    sort_order INTEGER     NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_model_audit_task_presets_type_key UNIQUE (task_type, task_key)
);

INSERT INTO model_audit_task_presets (task_type, task_key, title, prompt, expected, scenes, sort_order)
VALUES
    (
        'logic',
        'candy-shape-flavor',
        '糖果摸取：保证不同形状的苹果味和桃子味',
        $prompt$不使用任何外部工具回答以下问题：在一个黑色的袋子里放有三种口味的糖果，每种糖果有两种不同的形状（圆形和五角星形，不同的形状靠手感可以分辨）。现已知不同口味的糖和不同形状的数量统计如下表。参赛者需要在活动前决定摸出的糖果数目，那么，最少取出多少个糖果才能保证手中同时拥有不同形状的苹果味和桃子味的糖？（同时手中有圆形苹果味匹配五角星桃子味糖果，或者有圆形桃子味匹配五角星苹果味糖果都满足要求）

| 形状 | 苹果味 | 桃子味 | 西瓜味 |
| 圆形 | 7 | 9 | 8 |
| 五角星形 | 7 | 6 | 4 |$prompt$,
        '21',
        '[]'::jsonb,
        0
    ),
    (
        'render',
        'pelican-bicycle',
        '画一只骑自行车的鹈鹕',
        $prompt$不使用任何外部工具回答以下问题：创建一幅独立的 SVG 鹈鹕骑自行车 2D 循环动画。{sceneClause}在画面右下角用可见的 SVG text 元素显示本次校验码：{nonce}。只返回一个完整的 SVG，可使用内联 CSS 或 SMIL 动画；不要 HTML、JavaScript、外部图片、外部字体或其他外部资源。请直接在本次回复里输出完整的 SVG 源码，不要创建文件、不要调用工具、不要询问确认，也不要只描述计划或解释做法。$prompt$,
        '',
        '["热带海岛","海边木栈道","秋日林道","春日草坡","雨后湿地","黄昏公路","湖畔风车","雪山谷地"]'::jsonb,
        1
    )
ON CONFLICT (task_type, task_key) DO NOTHING;
