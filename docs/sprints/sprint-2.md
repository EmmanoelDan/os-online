# Sprint 2: pronto para divulgar

> 17/12/2026 · Objetivo: fechar o critério de divulgação da v1.0 ([5.1](../05-backlog.md#51-critério-para-divulgar-v10)) · Resultado: **6 de 6 itens concluídos**; os testes novos acharam **4 defeitos** que também foram corrigidos

## O que mudou

| Item | O que foi feito | Testes que provam |
|---|---|---|
| **Paginação** (DEF-05, RF19) | Cursor `(created_at, id)`, 50 por página (máx. 100), índice novo (migration `003`), botão "Carregar mais". Resposta de `GET /api/orders` passou a ser `{items, next_cursor}` ([ADR-11](../03-arquitetura.md#adr-11-paginação-por-cursor)) | `TestOrdersPagination`: 3 páginas sem repetição, filtros, entradas inválidas, cursor de outra empresa não vaza dados; E2E com 55 ordens |
| **Demo por visitante** (R01) | `POST /api/demo` cria uma assistência só para quem clicou; limpeza a cada 10 min (6 h de vida, máximo de 200 ativas); 5 seguidas por IP; sem senha possível ([ADR-10](../03-arquitetura.md#adr-10-demo-descartável-por-visitante)) | `TestDemoIsPrivatePerVisitor`, `TestDemoCleanupRemovesOldAndCapsActive`, `TestDemoDisabledReturns404` |
| **LGPD mínima** (RNF08) | `/privacidade`; aviso de projeto de demonstração no cadastro; "Minha conta" com exclusão imediata de tudo (pede a senha e o nome da empresa digitado; a demo não pede senha); `robots.txt` | `TestDeleteAccountRemovesAllData`: nada sobra no banco, o link do cliente morre e o e-mail fica livre; `TestDemoCanBeDeletedWithoutPassword`; E2E |
| **E2E no CI** (RNF13, RNF15) | 7 cenários Playwright contra o binário de verdade + Postgres. Todo teste falha se houver violação de CSP ou erro de JavaScript. axe (WCAG 2.1 A/AA) em 9 telas. Job novo `e2e` no GitHub Actions, com relatório anexado quando falha | a própria suíte, executada 2 vezes seguidas sem falha intermitente |
| **Medições** (RNF09, RNF15) | `cmd/loadtest` (teste de carga só com stdlib) com 5 mil OS; Lighthouse nas telas públicas. Resultados em [04-qualidade.md §4.6](../04-qualidade.md#46-medições) | p95 de 14 a 64 ms; Lighthouse 99/100/100 |
| **Dependabot e backup** (RNF11) | `dependabot.yml` (Go, npm, Actions, Docker; semanal, agrupado); [runbook](../06-operacao.md) com 3 camadas de backup; **restauração testada** com contagens e checksum idênticos | registro em 6.3 |

Além disso:
- **Cobertura do backend:** de 76% para **78%**.
- **Testes do backend:** 30 funções de teste, com o detector de corrida.

## Defeitos que os testes novos acharam

Isto é a razão de ter E2E, axe e Lighthouse: os quatro defeitos abaixo passaram pela Sprint 1 sem ninguém notar.

- **DEF-09, contraste:** o cinza do texto secundário tinha contraste de 3,6:1, e a WCAG AA exige 4,5:1.
- **DEF-10, botão do WhatsApp:** o texto branco sobre o verde tinha contraste de 3,45:1.
- **DEF-11, o link do cliente "pulava" ao carregar:** CLS de 0,146.
- **DEF-12, sem compressão:** o servidor não comprimia as respostas.

O efeito das correções no Lighthouse:

| | Antes | Depois |
|---|---|---|
| Desempenho (link do cliente) | 87 | **99** |
| Desempenho (login) | 93 | **99** |
| CLS (link do cliente) | 0,146 | **0,005** |
| JavaScript por visita | 290 KB | **91 KB** |
| SEO (login, cadastro, privacidade) | 91 | **100** |

Também apareceu um defeito no código **da própria sprint**: depois de excluir a conta, o aviso "Conta excluída" nunca aparecia, porque o redirecionamento para o login perdia a mensagem. O E2E pegou antes de chegar à `main`.

## Decisões tomadas durante a sprint

- **Demo por visitante, e não reset de 1 h.** O reset mais frequente só diminui a janela em que um conteúdo ofensivo fica visível; a demo individual elimina o problema.
- **A busca de clientes continua com 50 resultados.** É autocompletar ao abrir OS, não uma listagem; paginar não faria sentido ali.
- **`cmd/loadtest` em vez do k6.** Baixar e executar o binário do k6 foi bloqueado pela política de segurança do ambiente de desenvolvimento. Um teste de carga em Go puro faz o que precisávamos e roda em qualquer máquina com Go, sem instalar nada.
- **Cada teste E2E se apresenta com um IP diferente** (via `X-Forwarded-For`, com `TRUSTED_PROXY_HOPS=1` no servidor de teste). Os limites por IP são propositalmente baixos (5 demos seguidas) e, sem isso, a própria suíte seria bloqueada.
- **O SEO de 63 no link do cliente é proposital.** O `robots.txt` impede que buscadores indexem páginas com dados de clientes.

## Mudança que quebra compatibilidade

`GET /api/orders` passou a devolver `{"items": [...], "next_cursor": "..."}` em vez de uma lista. O front foi atualizado junto. Não há outros consumidores da API.

## Verificar depois do deploy

- [ ] Tudo de [06-operacao.md §6.2](../06-operacao.md#62-deploy), incluindo o campo `ip` no log.
- [ ] A migration `003_orders_pagination_idx.sql` aparece como aplicada no log.
- [ ] Clicar em "Entrar na conta demo" em duas abas anônimas: cada uma deve mostrar a própria assistência.
- [ ] Rodar o teste de carga contra produção com concorrência baixa e registrar em §4.6 (o Render gratuito vai ser bem mais lento que a medição local).
- [ ] Aprovar o primeiro lote de PRs do Dependabot.

## O que fica para depois da v1.0

Recuperar senha, editar cliente e dados de entrada da OS, captura de erros em produção (RNF16), técnicos com papéis. Ver [05-backlog.md](../05-backlog.md).
