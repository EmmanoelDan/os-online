import { enterDemo, expect, test } from './fixtures'

test('demo: abrir OS, orçar, avançar status, cliente acompanha e visitante apaga a demo', async ({ page, context }) => {
  await enterDemo(page)
  await expect(page.getByText('sua demonstração')).toBeVisible()

  // Abrir OS com cliente novo; "1.500" precisa virar R$ 1.500,00 (DEF-02).
  await page.getByRole('link', { name: '+ Nova ordem de serviço' }).click()
  await page.getByLabel('Nome').fill('Cliente E2E')
  await page.getByLabel('WhatsApp').fill('(85) 98888-7777')
  await page.getByLabel('Modelo').fill('iPhone 15 Pro')
  await page.getByLabel('Defeito relatado pelo cliente').fill('Câmera traseira não foca')
  await page.getByLabel('Valor estimado (R$)').fill('1.500')
  await page.getByRole('button', { name: 'Abrir ordem' }).click()

  await expect(page.getByText('Ordem aberta.')).toBeVisible()
  await expect(page.getByLabel('Valor do serviço (R$)')).toHaveValue('1.500,00')
  await expect(page.getByText('(85) 98888-7777')).toBeVisible()

  // Fluxo de status com mensagem para o cliente.
  await page.getByRole('button', { name: 'Iniciar análise' }).click()
  await expect(page.getByText('Status alterado para “Em análise”')).toBeVisible()
  await page.getByLabel('Diagnóstico técnico').fill('Módulo da câmera com defeito')
  await page.getByLabel('Valor do serviço (R$)').fill('1.750,90')
  await page.getByRole('button', { name: 'Salvar' }).click()
  await expect(page.getByText('De R$ 1.500,00 para R$ 1.750,90')).toBeVisible()
  await page.getByLabel('Mensagem para o cliente (opcional)').fill('Orçamento enviado no WhatsApp')
  await page.getByRole('button', { name: 'Enviar orçamento' }).click()
  await expect(page.locator('.page-head .badge')).toHaveText('Aguardando aprovação')

  // O cliente abre o link público: vê status e orçamento, mas não o histórico de valores.
  const code = (await page.locator('.track-code').innerText()).trim()
  const client = await context.newPage()
  await client.goto(`/acompanhar/${code}`)
  await expect(client.getByRole('heading', { name: 'iPhone 15 Pro' })).toBeVisible()
  await expect(client.getByText('Orçamento: R$ 1.750,90')).toBeVisible()
  await expect(client.getByText('Orçamento enviado no WhatsApp')).toBeVisible()
  await expect(client.getByText('Valor alterado')).toHaveCount(0)
  await expect(client.getByText('Cliente E2E')).toHaveCount(0)

  // Pular etapa não é oferecido; entregar só depois de pronto.
  await expect(page.getByRole('button', { name: 'Registrar entrega' })).toHaveCount(0)

  // O visitante apaga a própria demo (LGPD).
  await page.goto('/conta')
  await page.getByLabel(/Para confirmar, digite/).fill('Conserta Já Assistência Técnica')
  await page.getByRole('button', { name: 'Apagar demonstração' }).click()
  await expect(page.getByText('Demonstração apagada.')).toBeVisible()
  await client.reload()
  await expect(client.getByText('Não encontramos uma ordem com esse código')).toBeVisible()
})

test('cadastro: conta nova começa vazia e abre a primeira OS', async ({ page }) => {
  const email = `e2e-${Date.now()}-${Math.random().toString(36).slice(2, 8)}@teste.dev`
  await page.goto('/cadastro')
  await page.getByLabel('Nome da assistência').fill('Loja E2E')
  await page.getByLabel('Seu nome').fill('Pessoa Teste')
  await page.getByLabel('E-mail').fill(email)
  await page.getByLabel('Senha').fill('senha-forte-1')
  await page.getByRole('button', { name: 'Criar conta' }).click()

  await expect(page).toHaveURL(/\/painel$/)
  await expect(page.getByText('Nenhuma ordem por aqui.')).toBeVisible()
  await page.getByRole('link', { name: 'Abrir a primeira' }).click()
  await page.getByLabel('Nome').fill('Primeiro Cliente')
  await page.getByLabel('Modelo').fill('Notebook')
  await page.getByLabel('Defeito relatado pelo cliente').fill('Não liga')
  await page.getByRole('button', { name: 'Abrir ordem' }).click()
  await expect(page.getByRole('heading', { name: /OS #0001/ })).toBeVisible()

  // Sair e entrar de novo com a senha.
  await page.getByRole('button', { name: 'Sair' }).click()
  await page.getByLabel('E-mail').fill(email)
  await page.getByLabel('Senha').fill('senha-forte-1')
  await page.getByRole('button', { name: 'Entrar', exact: true }).click()
  await expect(page.locator('table.orders')).toContainText('Primeiro Cliente')
})

test('validação: valor ambíguo e telefone inválido são recusados com mensagem', async ({ page }) => {
  await enterDemo(page)
  await page.getByRole('link', { name: '+ Nova ordem de serviço' }).click()
  await page.getByLabel('Nome').fill('Teste Validação')
  await page.getByLabel('Modelo').fill('Moto G')
  await page.getByLabel('Defeito relatado pelo cliente').fill('Tela')

  await page.getByLabel('Valor estimado (R$)').fill('1,500')
  await page.getByRole('button', { name: 'Abrir ordem' }).click()
  await expect(page.getByText('Valor inválido. Use o formato 1.500,00')).toBeVisible()

  await page.getByLabel('Valor estimado (R$)').fill('')
  await page.getByLabel('WhatsApp').fill('abc')
  await page.getByRole('button', { name: 'Abrir ordem' }).click()
  await expect(page.getByText(/telefone inválido/)).toBeVisible()
  await expect(page).toHaveURL(/\/ordens\/nova$/)
})
