# 4. Qualidade

> Versão 0.3 · 17/12/2026 · atualizado após a [Sprint 2](sprints/sprint-2.md)

## 4.1 Estratégia de testes

| Nível | O que cobre | Ferramenta | Onde roda | Situação |
|---|---|---|---|---|
| **Unitário** | Máquina de estados, JWT, hash de senha | `go test` | CI, a cada push | ✅ |
| **Integração** | API inteira contra Postgres real: fluxo completo, isolamento entre empresas, concorrência, validação, autenticação, rate limit, conta demo | `go test` + `httptest` + serviço Postgres no GitHub Actions | CI, a cada push | ✅ |
| **Condições de corrida** | Todos os testes com o detector de corrida do Go | `go test -race` | CI | ✅ |
| **Ponta a ponta (E2E)** | 7 cenários no navegador contra o sistema de verdade: demo completa (abrir OS, orçar, avançar status, link do cliente, apagar a demo), cadastro e login, validações, paginação com 55 ordens, celular. **Todo teste falha se houver violação de CSP ou erro de JavaScript** | Playwright | CI, a cada push | ✅ |
| **Front-end unitário** | Funções de formatação: `parseMoney`, `centsToInput`, `formatPhone` (28 casos) | Vitest | CI, a cada push | ✅ (criado depois do DEF-02, que passou por falta dele) |
| **Carga** | RNF09: 6 cenários com 5 mil OS | `cmd/loadtest` (só stdlib) | Manual; resultados em 4.6 | ✅ |
| **Acessibilidade** | RNF15: WCAG 2.1 A/AA em 9 telas | axe (dentro dos testes E2E) + Lighthouse | axe no CI; Lighthouse manual | ✅ |

**Cobertura atual do backend:** 78% das instruções de `internal/...`, medida com `-coverpkg` para contar o que os testes de integração exercitam em `store`.

### Como rodar

```bash
make db     # sobe o Postgres local
make test   # unitários + integração (usa TEST_DATABASE_URL)
cd frontend && npm test   # testes do front (Vitest)
make e2e                  # ponta a ponta (com o sistema rodando na 8080)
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
| RF24 | `TestDemoIsPrivatePerVisitor`, `TestDemoCleanupRemovesOldAndCapsActive`, `TestDemoDisabledReturns404`; E2E "demo" | `api_test.go`, `e2e/fluxo-principal.spec.ts` |
| RF12, RF19 | `TestOrdersPagination`; E2E "painel pagina a lista" | `api_test.go`, `e2e/paginacao.spec.ts` |
| RNF08 | `TestDeleteAccountRemovesAllData`, `TestDemoCanBeDeletedWithoutPassword`; E2E "demo" (apaga a demo e o link do cliente para de funcionar) | idem |
| RNF09 | `TestGzipCompression`; `cmd/loadtest` (4.6) | `api_test.go` |
| RNF13, RNF14 | 7 cenários E2E, incluindo celular sem rolagem horizontal | `frontend/e2e/` |
| RNF15 | `expectAccessible` (axe) em 9 telas | `e2e/acessibilidade.spec.ts` |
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
| RF08, RF21 | **sem teste automatizado** (o autocompletar e o botão do WhatsApp foram verificados manualmente) | — |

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

**Situação:** todos os 8 defeitos da auditoria corrigidos. DEF-01, 02, 03, 04, 06, 07 e 08 na Sprint 1; DEF-05 na Sprint 2. Os defeitos encontrados durante a Sprint 2 estão em 4.5.1.

| ID | Severidade | Defeito | Como reproduzir | Correção |
|---|---|---|---|---|
| **DEF-01** | 🔴 Alta | O rate limit pode ser contornado. `clientIP` usa o **primeiro** IP do `X-Forwarded-For`, que é enviado pelo próprio cliente | 15 logins errados, cada um com `X-Forwarded-For: 1.2.3.N` diferente → 15 respostas 401, nenhuma 429 | ✅ Usar o IP adicionado pelo proxy confiável, configurável por `TRUSTED_PROXY_HOPS` (no Render é o **penúltimo**, por causa da Cloudflare; ver ADR-09). Teste de regressão: variar o header e esperar 429 |
| **DEF-02** | 🔴 Alta | `parseMoney("1.500")` devolve 150 centavos (R$ 1,50) em vez de R$ 1.500,00. Valor errado gravado sem aviso | Digitar `1.500` no valor da OS | ✅ Tratar ponto seguido de exatamente 3 dígitos como separador de milhar; testes com Vitest para `250`, `250,5`, `1.500`, `1.234,56`, `1,500.00`, texto inválido |
| **DEF-03** | 🟠 Média-alta | A API aceita `PATCH` de valor e diagnóstico numa OS entregue ou cancelada (viola RN05). Isso **muda o faturamento do passado** | `PATCH /api/orders/{id}` com `{"price_cents":1}` numa OS entregue → 200 | ✅ Recusar com 409 quando o status for final; teste de integração |
| **DEF-04** | 🟠 Média | Alterar o valor depois do orçamento enviado não fica no histórico (viola RN06). Em reparo, o valor foi de R$ 380 para R$ 9.999,99 sem nenhum evento novo | `PATCH` com `price_cents` numa OS `em_reparo` → o histórico continua com 3 eventos | ✅ Gravar um evento "valor alterado de X para Y" com o autor; mostrar no histórico interno |
| **DEF-05** | 🟠 Média | A lista de ordens para em 200 itens, e a de clientes em 50, sem avisar o usuário | Assistência com mais de 200 OS em "Todas" | ✅ Paginação por cursor (`created_at`, `id`) + botão "carregar mais" (RF19, ADR-11). A busca de clientes continua com 50 resultados, por ser autocompletar |
| **DEF-06** | 🟡 Baixa | `%` e `_` na busca viram curingas do `ILIKE` | Buscar `%` → devolve todas as 12 ordens | ✅ Escapar `\`, `%` e `_` antes de montar o padrão |
| **DEF-07** | 🟡 Baixa | O telefone aceita qualquer texto; o link do WhatsApp sai inválido | Cliente com telefone `abc` → 201 | ✅ Validar de 10 a 13 dígitos depois de remover a máscara; guardar só os dígitos |
| **DEF-08** | 🟠 Média | Faltam os cabeçalhos `Content-Security-Policy` e `Strict-Transport-Security` | `curl -I /` | ✅ CSP `default-src 'self'` (o front não usa recursos externos) + HSTS de 6 meses |

### 4.5.1 Encontrados pelos testes novos da Sprint 2

| ID | Severidade | Defeito | Quem achou | Correção |
|---|---|---|---|---|
| **DEF-09** | 🟠 Média | O texto secundário (`#7c8886`) tinha contraste de 3,6:1, e a WCAG AA exige 4,5:1. Afetava rótulos, datas, dicas e as etapas do link do cliente | axe, nos testes E2E | ✅ `#5f6b69` (5:1 ou mais em todos os fundos) |
| **DEF-10** | 🟡 Baixa | Texto branco sobre o verde do botão WhatsApp com contraste de 3,45:1 | axe | ✅ Verde `#16803f` (5:1) |
| **DEF-11** | 🟡 Baixa | O link do cliente "pulava" ao carregar (CLS 0,146; o limite bom é 0,1) | Lighthouse | ✅ Card ancorado no topo e altura reservada durante o carregamento: CLS 0,005 |
| **DEF-12** | 🟡 Baixa | O servidor não comprimia as respostas: 290 KB de JavaScript por visita | Lighthouse | ✅ gzip para texto e JSON: 91 KB (`TestGzipCompression`) |
| — | — | O aviso "Conta excluída" não aparecia depois de excluir a conta | E2E, **antes de chegar à `main`** | Corrigido na própria sprint (o aviso passou a ficar no estado de autenticação) |

## 4.6 Medições

### Carga (RNF09)

Uma assistência com **5.000 ordens** (60% entregues, 10% em cada um dos outros status), 10 requisições simultâneas por 15 s em cada cenário. Comando: `go run ./cmd/loadtest -email … -password … -concurrency 10 -duration 15s`.

**Ambiente:** local, 2 CPUs, Postgres 16 na mesma máquina. **Não representa o Render gratuito**, que tem uma fração de CPU e o banco do outro lado da rede; os números de produção devem ser medidos lá com concorrência baixa (ver [06-operacao.md](06-operacao.md#65-rotina)).

| Cenário | Req/s | p50 | p95 | p99 | Erros |
|---|---|---|---|---|---|
| Painel: em aberto (1ª página) | 976 | 9,3 ms | 21,0 ms | 28,3 ms | 0 |
| Painel: todas (1ª página) | 947 | 9,5 ms | 21,8 ms | 29,9 ms | 0 |
| Busca por cliente | 241 | 40,5 ms | 64,0 ms | 76,2 ms | 0 |
| Indicadores | 479 | 20,2 ms | 36,6 ms | 45,8 ms | 0 |
| Detalhe da OS | 1559 | 5,5 ms | 14,0 ms | 22,0 ms | 0 |
| Link público | 1399 | 6,0 ms | 16,2 ms | 24,0 ms | 0 |

**Leitura:** todos os cenários ficam bem abaixo da meta de 300 ms. A busca é o mais lento porque `ILIKE '%texto%'` não usa índice B-tree e varre as ordens da empresa. Se passar a importar, o caminho é um índice trigram (`pg_trgm`).

### Lighthouse (telas públicas, perfil móvel)

| Página | Desempenho | Acessibilidade | Boas práticas | SEO | LCP | TBT | CLS |
|---|---|---|---|---|---|---|---|
| Login | 99 | 100 | 100 | 100 | 1,4 s | 70 ms | 0 |
| Cadastro | 99 | 100 | 100 | 100 | 1,4 s | 70 ms | 0 |
| Link do cliente | 99 | 100 | 100 | 63* | 1,6 s | 40 ms | 0,005 |
| Privacidade | 100 | 100 | 100 | 100 | 1,4 s | 40 ms | 0 |

\* **Proposital:** o `robots.txt` bloqueia a indexação dos links de clientes, para que os dados deles não apareçam em buscadores.

## 4.7 Riscos

| ID | Risco | Impacto | Mitigação atual | Ação |
|---|---|---|---|---|
| R01 | ~~A conta demo é compartilhada~~ | — | ✅ **Resolvido:** cada visitante tem a própria demo (ADR-10) | — |
| R02 | Token no `localStorage` + XSS = sequestro de sessão | Alto se houver XSS | O React escapa todo texto; CSP restrita (DEF-08 ✅) | Avaliar cookie `HttpOnly` + `SameSite=Strict` |
| R03 | Dados pessoais de clientes reais (LGPD) | Jurídico | Política publicada, aviso de demonstração no cadastro, exclusão imediata da conta (RNF08 ✅) | **Antes de lojas reais usarem:** revisão por um profissional de direito e um canal de contato próprio para o titular dos dados |
| R04 | Cadastro aberto sem verificação de e-mail permite criar contas em massa | Banco do Neon gratuito enche | Rate limit no cadastro: 10 por minuto por IP | Verificação de e-mail junto com RF04 |
| R05 | O Neon gratuito só restaura as últimas 6 horas | Perda de dados | `pg_dump` semanal criptografado + restauração testada ([06-operacao.md](06-operacao.md)) | Manter a rotina |
