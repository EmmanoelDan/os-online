# 4. Qualidade

> Versão 0.2 · 17/12/2026 · atualizado após a [Sprint 1](sprints/sprint-1.md)

## 4.1 Estratégia de testes

| Nível | O que cobre | Ferramenta | Onde roda | Situação |
|---|---|---|---|---|
| **Unitário** | Máquina de estados, JWT, hash de senha | `go test` | CI, a cada push | ✅ |
| **Integração** | API inteira contra Postgres real: fluxo completo, isolamento entre empresas, concorrência, validação, autenticação, rate limit, conta demo | `go test` + `httptest` + serviço Postgres no GitHub Actions | CI, a cada push | ✅ |
| **Condições de corrida** | Todos os testes com o detector de corrida do Go | `go test -race` | CI | ✅ |
| **Ponta a ponta (E2E)** | O usuário entra na demo, abre uma OS, avança o status e abre o link público | Playwright | Hoje só manual; **falta entrar no CI** | ❌ |
| **Front-end unitário** | Funções de formatação: `parseMoney`, `centsToInput`, `formatPhone` (28 casos) | Vitest | CI, a cada push | ✅ (criado depois do DEF-02, que passou por falta dele) |
| **Carga** | RNF09 | k6 | Manual, antes da v1.0 | ❌ |
| **Acessibilidade** | RNF15 | axe / Lighthouse | Manual, antes da v1.0 | ❌ |

**Cobertura atual do backend:** 76% das instruções de `internal/...`, medida com `-coverpkg` para contar o que os testes de integração exercitam em `store`.

### Como rodar

```bash
make db     # sobe o Postgres local
make test   # unitários + integração (usa TEST_DATABASE_URL)
cd frontend && npm test   # testes do front (Vitest)
```

Sem `TEST_DATABASE_URL`, os testes de integração são pulados com aviso, e os unitários rodam normalmente.

## 4.2 Matriz de rastreabilidade

Liga cada requisito ou regra ao teste automatizado que o garante. Um requisito ✅ em [02-requisitos.md](02-requisitos.md) sem teste aqui é um risco.

| Requisito / regra | Teste(s) | Arquivo |
|---|---|---|
| RF01, RN09 | `TestLoginAndDuplicateEmail`, `TestAuthAndValidation` | `internal/httpapi/api_test.go` |
| RF02 | `TestLoginAndDuplicateEmail` | idem |
| RF11, RF14, RF15, RF16 | `TestFullOrderLifecycle` | idem |
| RF20, RN07 | `TestFullOrderLifecycle` (bloco do link público) | idem |
| RF23, RN08 | `TestFullOrderLifecycle` (bloco de indicadores) | idem |
| RF24 | `TestDemoSeedIsRepeatable` | idem |
| RN01 | `TestTenantIsolation` | idem |
| RN02 | `TestConcurrentOrderNumbersAreUnique`, `TestTenantIsolation` | idem |
| RN03, RN04 | `TestTransitions`, `TestEveryStatusReachesAFinalState`, `TestFullOrderLifecycle` (409) | `internal/domain/status_test.go` |
| RN05 | `TestFinalizedOrderIsReadOnly` | `api_test.go` |
| RN06 | `TestPriceChangeIsAudited`, `TestFormatBRL` | `api_test.go`, `status_test.go` |
| RN10 | `TestFullOrderLifecycle` (tamanho e busca sem diferenciar maiúsculas) | `api_test.go` |
| RNF01 | `TestPassword` | `internal/auth/auth_test.go` |
| RNF02 | `TestTokenRoundTrip`, `TestTokenRejectsTamperingAndExpiry` | idem |
| RNF03 | `TestLoginRateLimit`, `TestRateLimitCannotBeSpoofedWithForwardedFor`, `TestClientIPResolver` | `api_test.go`, `clientip_test.go` |
| RNF04 | `TestSecurityHeaders` | `api_test.go` |
| RNF05, RF07 | `TestAuthAndValidation`, `TestPhoneIsValidatedAndNormalized` | `api_test.go` |
| RF13 | `TestSearchTreatsWildcardsLiterally` | idem |
| RF14 (entrada de valor) | `parseMoney`, `centsToInput` | `frontend/src/format.test.ts` |
| RNF10 | `TestHealthAndSPAFallback` | idem |
| RF08, RF12, RF21 | **sem teste automatizado** (verificados manualmente; entram no E2E da Sprint 2) | — |

## 4.3 Definição de pronto (DoD)

Uma mudança só entra na `main` quando:

- [ ] o requisito ou defeito tem ID e critério de aceite em `02-requisitos.md` ou em `05-backlog.md`;
- [ ] a regra de negócio tem teste automatizado; **todo defeito corrigido ganha um teste que falhava antes da correção**;
- [ ] o CI está verde: `gofmt`, `go vet`, testes com `-race`, lint e build do front, build da imagem Docker;
- [ ] a cobertura do backend não caiu abaixo de 70%;
- [ ] a tela foi conferida em 390 px (celular) e em 1360 px (desktop);
- [ ] a mudança na API foi refletida na tabela de rotas do `README.md`;
- [ ] não há segredo no código nem nos logs.

## 4.4 Revisão de segurança (resumo)

| Item | Situação |
|---|---|
| Injeção de SQL | ✅ 100% das consultas são parametrizadas (`$1`, `$2`...); não há SQL montado com concatenação de valores |
| Acesso a dados de outra empresa | ✅ filtro por `org_id` + teste dedicado |
| Força bruta no login | ✅ rate limit por IP, sem falsificação pelo `X-Forwarded-For` (ADR-09) |
| Força bruta no código de acompanhamento | ✅ 31¹⁰ ≈ 8 × 10¹⁴ combinações + 60 tentativas por minuto por IP |
| Enumeração de e-mails | 🟡 o login responde em tempo igual e com mensagem genérica, mas o **cadastro** devolve 409 "e-mail já cadastrado". Aceito: é o padrão da maioria dos SaaS |
| XSS | ✅ o React escapa todo texto; não há `dangerouslySetInnerHTML`; CSP só permite scripts da própria origem, uma segunda barreira importante porque o token fica no `localStorage` |
| Adulteração do JWT | ✅ header fixo, HMAC comparado em tempo constante, expiração verificada |
| Dependências | ✅ backend com 1 dependência. 🟡 sem Dependabot configurado |

## 4.5 Defeitos encontrados

Encontrados na auditoria de 17/12/2026, **todos reproduzidos** contra a aplicação rodando localmente. Cada correção da Sprint 1 veio com um teste que falhava antes dela; os detalhes estão no [relatório da sprint](sprints/sprint-1.md).

**Situação:** DEF-01, 02, 03, 04, 06, 07 e 08 ✅ corrigidos na Sprint 1 · DEF-05 aberto (Sprint 2).

| ID | Severidade | Defeito | Como reproduzir | Correção |
|---|---|---|---|---|
| **DEF-01** | 🔴 Alta | O rate limit pode ser contornado. `clientIP` usa o **primeiro** IP do `X-Forwarded-For`, que é enviado pelo próprio cliente | 15 logins errados, cada um com `X-Forwarded-For: 1.2.3.N` diferente → 15 respostas 401, nenhuma 429 | ✅ Usar o IP adicionado pelo proxy confiável, configurável por `TRUSTED_PROXY_HOPS` (no Render é o **penúltimo**, por causa da Cloudflare; ver ADR-09). Teste de regressão: variar o header e esperar 429 |
| **DEF-02** | 🔴 Alta | `parseMoney("1.500")` devolve 150 centavos (R$ 1,50) em vez de R$ 1.500,00. Valor errado gravado sem aviso | Digitar `1.500` no valor da OS | ✅ Tratar ponto seguido de exatamente 3 dígitos como separador de milhar; testes com Vitest para `250`, `250,5`, `1.500`, `1.234,56`, `1,500.00`, texto inválido |
| **DEF-03** | 🟠 Média-alta | A API aceita `PATCH` de valor e diagnóstico numa OS entregue ou cancelada (viola RN05). Isso **muda o faturamento do passado** | `PATCH /api/orders/{id}` com `{"price_cents":1}` numa OS entregue → 200 | ✅ Recusar com 409 quando o status for final; teste de integração |
| **DEF-04** | 🟠 Média | Alterar o valor depois do orçamento enviado não fica no histórico (viola RN06). Em reparo, o valor foi de R$ 380 para R$ 9.999,99 sem nenhum evento novo | `PATCH` com `price_cents` numa OS `em_reparo` → o histórico continua com 3 eventos | ✅ Gravar um evento "valor alterado de X para Y" com o autor; mostrar no histórico interno |
| **DEF-05** | 🟠 Média | A lista de ordens para em 200 itens, e a de clientes em 50, sem avisar o usuário | Assistência com mais de 200 OS em "Todas" | Paginação por cursor (`created_at`, `id`) + botão "carregar mais" (RF19) |
| **DEF-06** | 🟡 Baixa | `%` e `_` na busca viram curingas do `ILIKE` | Buscar `%` → devolve todas as 12 ordens | ✅ Escapar `\`, `%` e `_` antes de montar o padrão |
| **DEF-07** | 🟡 Baixa | O telefone aceita qualquer texto; o link do WhatsApp sai inválido | Cliente com telefone `abc` → 201 | ✅ Validar de 10 a 13 dígitos depois de remover a máscara; guardar só os dígitos |
| **DEF-08** | 🟠 Média | Faltam os cabeçalhos `Content-Security-Policy` e `Strict-Transport-Security` | `curl -I /` | ✅ CSP `default-src 'self'` (o front não usa recursos externos) + HSTS de 6 meses |

## 4.6 Riscos

| ID | Risco | Impacto | Mitigação atual | Ação |
|---|---|---|---|---|
| R01 | A **conta demo é compartilhada**: um visitante pode escrever algo ofensivo, que os próximos visitantes e quem abrir o link público dela vão ver | Imagem do portfólio | Reset a cada 6 h | Reduzir o reset para 1 h ou criar uma assistência demo por visitante (descartável) |
| R02 | Token no `localStorage` + XSS = sequestro de sessão | Alto se houver XSS | O React escapa todo texto; CSP restrita (DEF-08 ✅) | Avaliar cookie `HttpOnly` + `SameSite=Strict` |
| R03 | Dados pessoais de clientes reais sem base legal documentada (LGPD) | Jurídico | — | RNF08 antes de convidar lojas reais; enquanto isso, deixar claro que é um projeto de demonstração |
| R04 | Cadastro aberto sem verificação de e-mail permite criar contas em massa | Banco do Neon gratuito enche | Rate limit no cadastro: 10 por minuto por IP | Verificação de e-mail junto com RF04 |
| R05 | O Neon gratuito tem histórico de backup curto | Perda de dados | — | RNF11: documentar `pg_dump` periódico |
