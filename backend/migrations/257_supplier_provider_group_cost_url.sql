-- 供应商分组花费地址：用于按分组拉取上游花费明细，供上游成本核对页做分组对比。
--
-- 为什么要单独一列而不是复用 usage_cost_url：
--   usage_cost_url 指向的是「供应商维度汇总值」接口（sub2api 的 stats 返回 today_actual_cost，
--   newapi 的 stat 只返回总额），拿不到分组拆分。分组对比必须另有入口。
--
-- 默认留空表示「按供应商类型使用内置默认地址」：
--   sub2api 在客户端内回退到 snapshot-v2 默认模板（见 supplierSub2APIDefaultGroupCostURL）；
--   newapi 本期不实现分组拉取，留空即跳过该供应商，不产生任何上游请求。
--
-- 供应商类型模板同步加列，便于新建供应商时从模板继承，无需逐个手填。
ALTER TABLE supplier_providers
    ADD COLUMN IF NOT EXISTS group_cost_url TEXT NOT NULL DEFAULT '';

ALTER TABLE supplier_provider_types
    ADD COLUMN IF NOT EXISTS group_cost_url TEXT NOT NULL DEFAULT '';
