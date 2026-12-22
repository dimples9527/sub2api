import { describe, expect, it } from 'vitest'
import {
  defaultPaymentRechargeOptions,
  formatPaymentRechargeOptions,
  normalizePaymentRechargeOptions,
  parsePaymentRechargeOptionsInput,
} from '../paymentRechargeOptions'

describe('paymentRechargeOptions', () => {
  it('formats stored options and falls back to defaults', () => {
    expect(formatPaymentRechargeOptions([10, 5, 10, 2.345])).toBe('2.35, 5, 10')
    expect(formatPaymentRechargeOptions([])).toBe(defaultPaymentRechargeOptions.join(', '))
    expect(formatPaymentRechargeOptions(null)).toBe(defaultPaymentRechargeOptions.join(', '))
  })

  it('parses comma, Chinese comma and whitespace separated input', () => {
    expect(parsePaymentRechargeOptionsInput('10, 5，20 5')).toEqual([5, 10, 20])
    expect(parsePaymentRechargeOptionsInput('1.234，2')).toEqual([1.23, 2])
  })

  it('rejects empty or invalid option lists', () => {
    expect(parsePaymentRechargeOptionsInput('')).toBeNull()
    expect(parsePaymentRechargeOptionsInput('0, 10')).toBeNull()
    expect(parsePaymentRechargeOptionsInput('10, abc')).toBeNull()
    expect(normalizePaymentRechargeOptions([])).toBeNull()
    expect(normalizePaymentRechargeOptions([-1])).toBeNull()
    expect(normalizePaymentRechargeOptions([Infinity])).toBeNull()
  })
})
