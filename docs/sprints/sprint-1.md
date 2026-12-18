# Sprint 1: corrigir o que existe

> 17/12/2026 · Objetivo: corrigir os defeitos da auditoria antes de qualquer funcionalidade nova · Resultado: **7 de 7 itens planejados concluídos**

## Como foi feito

Cada defeito seguiu o mesmo ciclo (TDD):

1. **Teste primeiro.** Escrever um teste que reproduz o defeito e **ver ele falhar**.
2. **Corrigir** o código.
3. **Ver o teste passar**, junto com toda a suíte, incluindo o detector de condição de corrida (`-race`).

Saída dos testes novos **antes** das correções (trecho):

```
--- FAIL: TestRateLimitCannotBeSpoofedWithForwardedFor
    trocar o X-Forwarded-For não pode zerar o rate limit
--- FAIL: TestFinalizedOrderIsReadOnly
    PATCH /api/orders/…: status 200, esperado 409
--- FAIL: TestPriceChangeIsAudited
    esperava 1 evento novo, veio 0
--- FAIL: TestSearchTreatsWildcardsLiterally
    busca "%25" devolveu 1 ordens; curinga não pode casar tudo
--- FAIL: TestPhoneIsValidatedAndNormalized
    POST /api/orders: status 201, esperado 422
--- FAIL: TestSecurityHeaders
    /: CSP sem "default-src 'self'" (veio "")
```

No front: `16 failed | 12 passed` em `format.test.ts` antes de corrigir o `parseMoney`. Depois: `28 passed`.

## O que mudou

| Defeito | Correção | Testes que provam |
|---|---|---|
| **DEF-01** rate limit falsificável | O IP vem do N-ésimo item de trás para frente do `X-Forwarded-For`, com N = `TRUSTED_PROXY_HOPS`. O padrão `0` ignora o header; no Render é `2`. O IP resolvido vai para o log | `TestRateLimitCannotBeSpoofedWithForwardedFor`, `TestClientIPResolver` (7 casos) |
| **DEF-02** "1.500" virava R$ 1,50 | `parseMoney` reescrito: vírgula é decimal, ponto seguido de 3 dígitos é milhar, entrada ambígua devolve erro em vez de gravar um valor errado. `centsToInput` passou a formatar com milhar (`1.500,00`) | `format.test.ts`: 28 casos, inclusive ida e volta com `centsToInput` |
| **DEF-03** OS finalizada editável pela API | `UpdateOrder` trava a linha (`FOR UPDATE`) e recusa com 409 `order_finalized` | `TestFinalizedOrderIsReadOnly` |
| **DEF-04** mudança de valor sem rastro | Migration `002_event_kind.sql` cria `order_events.kind`. Toda mudança de valor grava um evento `price_change` ("De R$ X para R$ Y", com autor) na mesma transação. O link público mostra só os eventos de status | `TestPriceChangeIsAudited`, `TestFormatBRL` |
| **DEF-06** `%` e `_` como curinga | Padrão do `ILIKE` montado com escape; busca por número aceita `#0012` | `TestSearchTreatsWildcardsLiterally` |
| **DEF-07** telefone livre | Aceita máscara comum, exige de 10 a 13 dígitos, guarda só os dígitos; o front formata na exibição. A conta demo passa pela mesma validação | `TestPhoneIsValidatedAndNormalized`, `formatPhone` (5 casos) |
| **DEF-08** sem CSP e HSTS | CSP só com a própria origem (`default-src 'self'`, `frame-ancestors 'none'`, `object-src 'none'`...) e HSTS de 6 meses | `TestSecurityHeaders` + fluxo completo no navegador sem nenhuma violação de CSP no console |

**Também mudou:**
- **CI:** `npm test` (Vitest) entrou na pipeline.
- **Cobertura do backend:** de 74% para **76%**.
- **Interface:**
  - o histórico mostra as mudanças de valor com um marcador próprio;
  - o formulário avisa "Toda mudança de valor fica registrada no histórico";
  - erros 409 aparecem para o usuário.

## Decisões tomadas durante a sprint

- **RN06 ficou mais ampla que o planejado.** A regra registrava só as mudanças de valor depois do orçamento; passou a registrar **toda** mudança de valor. É mais simples (não depende do status) e dá auditoria completa.
- **No Render são 2 proxies, não 1.** A primeira versão da correção do DEF-01 usava o último IP do header. Antes de fechar, conferimos como o Render funciona: a Cloudflare fica na frente do proxy do Render, então o último IP é o da Cloudflare. Com 1, todos os usuários atendidos pelo mesmo servidor da Cloudflare dividiriam um único limite e seriam bloqueados juntos. Registrado no [ADR-09](../03-arquitetura.md#adr-09-ip-do-cliente-atrás-de-proxies).

## Verificar depois do deploy

- [ ] Acessar o sistema publicado e conferir nos logs do Render se o campo `ip` mostra o seu IP público (e não um IP da Cloudflare nem um interno `10.x`). Se não mostrar, ajustar `TRUSTED_PROXY_HOPS` e atualizar o ADR-09.
- [ ] Abrir o painel e o link público em produção e conferir no console do navegador que não há violações de CSP.
- [ ] A migration `002_event_kind.sql` roda sozinha na subida; conferir no log a linha `migration aplicada`.

## Ficou para a Sprint 2

DEF-05 (paginação), teste E2E no CI, risco da demo compartilhada (R01), LGPD mínima, medição de desempenho e de acessibilidade. Ver [05-backlog.md](../05-backlog.md).
