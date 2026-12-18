# 5. Backlog e plano até a v1.0

> Versão 0.3 · 17/12/2026 · Sprints 1 e 2 concluídas

## 5.1 Critério para divulgar (v1.0)

O projeto só vai para o currículo e para o LinkedIn quando **todos** os itens abaixo estiverem feitos:

- [x] Defeitos 🔴 corrigidos, cada um com teste de regressão: DEF-01, DEF-02
- [x] Regras de negócio garantidas na API: DEF-03, DEF-04
- [x] Cabeçalhos de segurança: DEF-08
- [x] Teste ponta a ponta do fluxo principal rodando no CI (RNF13)
- [x] Testes do front para as funções de dinheiro (Vitest)
- [x] Aviso de projeto de demonstração e política de privacidade mínima (RNF08, R03)
- [x] Risco da demo compartilhada tratado (R01)
- [x] Medição de desempenho registrada (RNF09) e auditoria Lighthouse ≥ 90 em acessibilidade (RNF15)
- [ ] Deploy no ar com o link da demo no README e no portfólio

## 5.2 Itens priorizados

Estimativa em pontos relativos (1 = poucas horas, 5 = alguns dias).

### Sprint 1: corrigir o que existe ✅ concluída em 17/12/2026 ([relatório](sprints/sprint-1.md))

| # | Item | Origem | Pts | Situação |
|---|---|---|---|---|
| 1 | Corrigir o IP real atrás do proxy + teste de falsificação | DEF-01 | 1 | ✅ |
| 2 | Corrigir `parseMoney` + configurar Vitest + casos de teste | DEF-02 | 2 | ✅ |
| 3 | Bloquear edição de OS finalizada na API (409) + teste | DEF-03 | 1 | ✅ |
| 4 | Evento "valor alterado" no histórico + teste | DEF-04 | 2 | ✅ |
| 5 | CSP e HSTS + teste dos headers | DEF-08 | 1 | ✅ |
| 6 | Escapar curingas na busca + validar telefone | DEF-06, DEF-07 | 1 | ✅ |

### Sprint 2: pronto para divulgar ✅ concluída em 17/12/2026 ([relatório](sprints/sprint-2.md))

| # | Item | Origem | Pts | Situação |
|---|---|---|---|---|
| 7 | Teste E2E com Playwright no CI (demo → abrir OS → avançar status → link público) | RNF13 | 3 | ✅ 7 cenários, com axe e verificação de CSP |
| 8 | Paginação nas listas de ordens e clientes | DEF-05, RF19 | 3 | ✅ ordens; clientes ficaram como autocompletar (decisão) |
| 9 | Demo: reset de 1 h ou assistência demo por visitante | R01 | 2 | ✅ demo por visitante (ADR-10) |
| 10 | Página de privacidade + aviso de demonstração | RNF08 | 1 | ✅ + exclusão da conta |
| 11 | Teste de carga e Lighthouse; registrar os números | RNF09, RNF15 | 2 | ✅ `cmd/loadtest` no lugar do k6 (ver relatório) |
| 12 | Dependabot + procedimento de backup documentado | 4.4, RNF11 | 1 | ✅ + restauração testada |

### Depois da v1.0 (deveria ter)

| Item | Origem |
|---|---|
| Recuperar senha por e-mail (e verificar o e-mail no cadastro) | RF04, R04 |
| Alterar senha e perfil | RF05 |
| Editar cliente e dados de entrada da OS | RF09, RF17 |
| Decidir a regra de abandono (`pronto` → `cancelado` após N dias) | ponto em aberto da RN03 |

### Futuro (pode ter)

| Item | Origem |
|---|---|
| Técnicos com papéis e permissões | RF06 |
| Cliente aprova o orçamento pelo link | RF22 |
| Comprovante de entrada em PDF | RF18 |
| Histórico de ordens por cliente | RF10 |
| Pagamento do orçamento via Pix | escopo futuro |
| Row Level Security no Postgres como segunda barreira de isolamento | ADR-02 |

## 5.3 Como trabalhar este backlog

1. Crie uma **issue no GitHub** para cada item, com o ID no título (ex.: `DEF-01: rate limit contornável via X-Forwarded-For`).
2. Um **branch e um pull request por item**, citando a issue (`Closes #N`). O CI precisa passar antes do merge.
3. Ao concluir, atualize o status em `02-requisitos.md` e `04-qualidade.md`, e marque o item em 5.1.

Esse histórico de issues e PRs também conta no portfólio: mostra que você trabalha com processo, não só com código.
