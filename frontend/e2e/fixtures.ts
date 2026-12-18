import AxeBuilder from '@axe-core/playwright'
import { test as base, expect, type Page } from '@playwright/test'

/**
 * Todo teste falha se o navegador registrar violação de Content-Security-Policy ou erro de
 * JavaScript. Erros HTTP esperados (ex.: 422 de validação) não contam.
 */
export const test = base.extend<{ problems: string[]; clientIp: string }>({
  // Cada teste aparece para a API como um IP diferente (o servidor de E2E roda com
  // TRUSTED_PROXY_HOPS=1, como atrás de um proxy). Assim os limites por IP, que são
  // propositalmente baixos (ex.: 5 demos seguidas), não derrubam a suíte.
  clientIp: [
    async ({ context }, use) => {
      const ip = `10.${rnd()}.${rnd()}.${rnd()}`
      await context.setExtraHTTPHeaders({ 'X-Forwarded-For': ip })
      await use(ip)
    },
    { auto: true },
  ],
  problems: [
    async ({ page }, use) => {
      const problems: string[] = []
      page.on('pageerror', (e) => problems.push(`erro JS: ${e.message}`))
      page.on('console', (m) => {
        if (m.type() === 'error' && /Content Security Policy|Refused to/i.test(m.text())) problems.push(`CSP: ${m.text()}`)
      })
      await use(problems)
      expect(problems, 'o navegador registrou problemas').toEqual([])
    },
    { auto: true },
  ],
})

const rnd = () => Math.floor(Math.random() * 254) + 1

export { expect }

/** Entra numa demo nova (só deste teste) e espera o painel carregar. */
export async function enterDemo(page: Page) {
  await page.goto('/')
  await page.getByRole('button', { name: 'Entrar na conta demo' }).click()
  await expect(page).toHaveURL(/\/painel$/)
  await expect(page.locator('table.orders tbody tr').first()).toBeVisible()
}

/** Falha em violações WCAG 2.1 A/AA graves ou críticas (RNF15). */
export async function expectAccessible(page: Page, context: string) {
  const results = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze()
  const serious = results.violations
    .filter((v) => v.impact === 'serious' || v.impact === 'critical')
    .map((v) => `${v.id} (${v.impact}): ${v.help} → ${v.nodes.map((n) => n.target.join(' ')).slice(0, 3).join(' | ')}`)
  expect(serious, `acessibilidade em ${context}`).toEqual([])
}

export async function expectNoHorizontalScroll(page: Page) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
  expect(overflow, 'página não pode rolar na horizontal').toBeLessThanOrEqual(1)
}
