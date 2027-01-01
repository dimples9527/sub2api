package repository

import "fmt"

// supplierSubscriptionCostFactorsCTE 为每个订阅生成「额度消耗 → 真实充值金额」的折算系数：
// 实付金额（按余额充值倍率折算为平台 USD 口径）÷ 套餐周期总额度。
// 例如月卡 ¥59 / 600 额度、充值倍率 1 时系数为 59/600，500 额度折算为 49.17。
//
// 套餐通过 user_subscriptions.group_id 关联，优先匹配有效期一致的套餐，
// 避免同分组多档套餐时取错价格；匹配不到时退回在售套餐或最早套餐。
const supplierSubscriptionCostFactorsCTE = `supplier_subscription_cost_factors AS (
  SELECT DISTINCT ON (us.id)
         us.id AS subscription_id,
         CASE
           WHEN plan.quota_limit > 0
            AND CASE
                  WHEN UPPER(COALESCE(plan.currency, '')) = 'USD' THEN plan.price
                  ELSE plan.price * COALESCE(
                    (SELECT NULLIF(BTRIM(s.value), '')::NUMERIC
                       FROM settings s
                      WHERE s.key = 'BALANCE_RECHARGE_MULTIPLIER'
                      LIMIT 1),
                    1
                  )
                END > 0
             THEN CASE
                    WHEN UPPER(COALESCE(plan.currency, '')) = 'USD' THEN plan.price
                    ELSE plan.price * COALESCE(
                      (SELECT NULLIF(BTRIM(s.value), '')::NUMERIC
                         FROM settings s
                        WHERE s.key = 'BALANCE_RECHARGE_MULTIPLIER'
                        LIMIT 1),
                      1
                    )
                  END / plan.quota_limit
           ELSE 1
         END AS cost_factor
  FROM user_subscriptions us
  LEFT JOIN (
    SELECT p.id, p.group_id, p.price, p.currency, p.validity_days, p.validity_unit, p.for_sale,
           CASE
             WHEN LOWER(COALESCE(p.validity_unit, '')) IN ('month', 'months') THEN g.monthly_limit_usd * p.validity_days
             WHEN LOWER(COALESCE(p.validity_unit, '')) IN ('week', 'weeks') THEN g.weekly_limit_usd * p.validity_days
             WHEN LOWER(COALESCE(p.validity_unit, '')) IN ('day', 'days') THEN g.daily_limit_usd * p.validity_days
             ELSE COALESCE(g.monthly_limit_usd, g.weekly_limit_usd, g.daily_limit_usd)
           END AS quota_limit,
           CASE LOWER(COALESCE(p.validity_unit, ''))
             WHEN 'month' THEN p.validity_days * 30
             WHEN 'months' THEN p.validity_days * 30
             WHEN 'week' THEN p.validity_days * 7
             WHEN 'weeks' THEN p.validity_days * 7
             ELSE p.validity_days
           END AS plan_days
    FROM subscription_plans p
    JOIN groups g ON g.id = p.group_id
  ) plan ON plan.group_id = us.group_id
  ORDER BY us.id,
           (plan.plan_days = GREATEST(1, ROUND(EXTRACT(EPOCH FROM (us.expires_at - us.starts_at)) / 86400))::INT) DESC,
           plan.for_sale DESC NULLS LAST,
           plan.id ASC NULLS LAST
)`

// supplierLocalCostSQL 返回供应商模块统计「本地成本」的统一 SQL 表达式。
//
// 余额扣费行保留 usage_logs.actual_cost（用户真实扣费）。
// 订阅扣费行的 actual_cost 是套餐额度消耗（会被额度放大倍率放大），需按
// supplier_subscription_cost_factors 折算为真实充值金额；找不到套餐时退回 actual_cost。
// 使用本表达式的查询必须 LEFT JOIN supplier_subscription_cost_factors scf
// ON scf.subscription_id = <usage_logs 别名>.subscription_id。
func supplierLocalCostSQL(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return fmt.Sprintf(
		"CASE WHEN %sbilling_type = 1 THEN %sactual_cost * COALESCE(scf.cost_factor, 1) ELSE %sactual_cost END",
		prefix, prefix, prefix,
	)
}

// supplierSubscriptionRealCostSQL 只统计订阅扣费行折算后的真实成本，余额扣费行记 0。
// 用于在供应商页面单独展示「订阅真实成本」，需同样 LEFT JOIN supplier_subscription_cost_factors scf。
func supplierSubscriptionRealCostSQL(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return fmt.Sprintf(
		"CASE WHEN %sbilling_type = 1 THEN %sactual_cost * COALESCE(scf.cost_factor, 1) ELSE 0 END",
		prefix, prefix,
	)
}

// supplierLocalCostUsageLogsSQL 是 supplierLocalCostSQL 在固定使用 usage_logs 别名时的常量形式，
// 供拼接在常量查询语句里的看板 SQL 复用。
const supplierLocalCostUsageLogsSQL = "CASE WHEN usage_logs.billing_type = 1 THEN usage_logs.actual_cost * COALESCE(scf.cost_factor, 1) ELSE usage_logs.actual_cost END"
