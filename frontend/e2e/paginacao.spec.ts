import { expect, test } from './fixtures'

// DEF-05: com mais ordens que uma página (50), o painel oferece "Carregar mais".
test('painel pagina a lista de ordens', async ({ page, request }) => {
  const email = `pag-${Date.now()}-${Math.random().toString(36).slice(2, 8)}@teste.dev`
  const reg = await request.post('/api/auth/register', {
    data: { org_name: 'Loja Paginação E2E', name: 'Dono', email, password: 'senha-forte-1' },
  })
  expect(reg.status()).toBe(201)
  const { token } = await reg.json()
  const headers = { Authorization: `Bearer ${token}` }
  const total = 55
  for (let i = 1; i <= total; i++) {
    const r = await request.post('/api/orders', {
      headers,
      data: { customer: { name: `Cliente ${i}` }, device: `Aparelho ${i}`, reported_issue: 'Teste' },
    })
    expect(r.status()).toBe(201)
  }

  await page.addInitScript((t) => localStorage.setItem('osonline.token', t), token)
  await page.goto('/painel')
  const rows = page.locator('table.orders tbody tr')
  await expect(rows).toHaveCount(50)
  await expect(page.getByText('50 ordens até agora')).toBeVisible()
  // A mais nova vem primeiro.
  await expect(rows.first()).toContainText(`Cliente ${total}`)

  await page.getByRole('button', { name: 'Carregar mais' }).click()
  await expect(rows).toHaveCount(total)
  await expect(page.getByRole('button', { name: 'Carregar mais' })).toHaveCount(0)
  await expect(rows.last()).toContainText('Cliente 1')
})
