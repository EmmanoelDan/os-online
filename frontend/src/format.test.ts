import { describe, expect, it } from 'vitest'
import { centsToInput, formatPhone, parseMoney } from './format'

describe('parseMoney', () => {
  it.each([
    ['', 0],
    ['250', 25000],
    ['250,5', 25050],
    ['250,00', 25000],
    ['0,99', 99],
    // DEF-02: ponto seguido de 3 dígitos é separador de milhar, não decimal
    ['1.500', 150000],
    ['1.234.567', 123456700],
    ['1.234,56', 123456],
    ['R$ 1.500,00', 150000],
    ['12.5', 1250],
    ['12.50', 1250],
    ['1,500.00', 150000],
  ])('%j -> %i centavos', (input, cents) => {
    expect(parseMoney(input)).toBe(cents)
  })

  it.each(['abc', '-50', '1,500', '12,345', '1.23.4', '1..5', ',5', '10,', '1.2345,00', '12 reais'])(
    '%j é inválido',
    (input) => {
      expect(parseMoney(input)).toBeNaN()
    },
  )

  it('ida e volta com centsToInput', () => {
    for (const cents of [0, 5, 99, 25050, 150000, 123456700]) {
      expect(parseMoney(centsToInput(cents))).toBe(cents)
    }
  })
})

describe('formatPhone', () => {
  it.each([
    ['85998123344', '(85) 99812-3344'],
    ['8532123344', '(85) 3212-3344'],
    ['5585998123344', '+55 (85) 99812-3344'],
    ['', ''],
    ['123', '123'],
  ])('%j -> %j', (digits, shown) => {
    expect(formatPhone(digits)).toBe(shown)
  })
})
