import { enterDemo, expect, expectAccessible, expectNoHorizontalScroll, test } from './fixtures'

// RNF15: as telas principais não podem ter violações WCAG 2.1 AA graves ou críticas.
test('telas públicas acessíveis', async ({ page }) => {
  for (const [path, name] of [['/entrar', 'login'], ['/cadastro', 'cadastro'], ['/privacidade', 'privacidade']]) {
    await page.goto(path)
    await expectAccessible(page, name)
  }
})

test('telas do painel acessíveis', async ({ page }) => {
  await enterDemo(page)
  await expectAccessible(page, 'painel')
  await page.locator('table.orders tbody tr a').first().click()
  await expect(page.locator('.timeline')).toBeVisible()
  await expectAccessible(page, 'detalhe da OS')
  await page.goto('/ordens/nova')
  await expectAccessible(page, 'nova OS')
  await page.goto('/conta')
  await expectAccessible(page, 'minha conta')
})

test('celular: painel e link do cliente sem rolagem horizontal e acessíveis @mobile', async ({ page }) => {
  await enterDemo(page)
  await expectNoHorizontalScroll(page)
  await page.locator('table.orders tbody tr a').first().click()
  const code = (await page.locator('.track-code').innerText()).trim()
  await expectNoHorizontalScroll(page)
  await page.goto(`/acompanhar/${code}`)
  await expect(page.locator('.steps')).toBeVisible()
  await expectNoHorizontalScroll(page)
  await expectAccessible(page, 'link do cliente (celular)')
})
