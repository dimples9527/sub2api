export const defaultPaymentRechargeOptions = [2, 5, 10, 20, 50, 100, 200, 500, 1000, 2000, 5000]

export function formatPaymentRechargeOptions(options: number[] | null | undefined): string {
  return (
    normalizePaymentRechargeOptions(options || defaultPaymentRechargeOptions) ||
    defaultPaymentRechargeOptions
  ).join(', ')
}

export function parsePaymentRechargeOptionsInput(raw: string): number[] | null {
  const values = raw
    .split(/[,，\s]+/)
    .map((token) => token.trim())
    .filter((token) => token.length > 0)
    .map((token) => Number(token))

  return normalizePaymentRechargeOptions(values)
}

export function normalizePaymentRechargeOptions(values: number[]): number[] | null {
  if (values.length === 0) return null
  const normalized = values.map((value) => Math.round(value * 100) / 100)
  if (normalized.some((value) => !Number.isFinite(value) || value <= 0)) {
    return null
  }
  return Array.from(new Set(normalized)).sort((a, b) => a - b)
}
