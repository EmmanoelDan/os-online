# OS Online

**Gestão de ordens de serviço para assistências técnicas**: abertura da OS, diagnóstico, orçamento, reparo e entrega, com um **link público** para o cliente acompanhar o reparo sem ligar para a loja.

[![CI](https://github.com/SEU-USUARIO/os-online/actions/workflows/ci.yml/badge.svg)](https://github.com/SEU-USUARIO/os-online/actions/workflows/ci.yml)

🔗 **Demo:** https://os-online.onrender.com (clique em *Entrar na conta demo*: cada visitante ganha uma assistência só dele, sem cadastro)
> O plano gratuito do Render hiberna o serviço depois de 15 min sem acesso, então o primeiro acesso pode levar uns 30 s.

![Painel](docs/painel.png)

| Ordem de serviço | Link do cliente (mobile) |
|---|---|
| ![Detalhe da ordem](docs/ordem.png) | <img src="docs/rastreio-mobile.png" width="300" alt="Página pública de acompanhamento" /> |

---

## O que o sistema faz

- **Multiempresa (multi-tenant):** cada assistência tem a própria conta e só enxerga os próprios clientes e ordens.
- **Fluxo de status com regras de negócio**, validado no servidor:

  ```
  recebido ─► em_analise ─► aguardando_aprovacao ─► em_reparo ─► pronto ─► entregue
      │            │  └──────────────────────────────►┘
      └────────────┴───────────────┴──► cancelado
  ```
  Não dá para pular etapas, e uma ordem em reparo não pode mais ser cancelada. Toda mudança gera um evento no histórico com autor e data.
- **Link de acompanhamento** (`/acompanhar/S9RRWVX874`) com botão de envio por WhatsApp. O cliente vê o progresso e o orçamento, mas não vê dados internos.
- **Painel** com indicadores (em aberto, aguardando aprovação, prontas, faturamento de 30 dias), filtros por status e busca.
- **Demo individual:** cada clique em "Entrar na conta demo" cria uma assistência descartável com 12 ordens realistas, que só aquele visitante vê e que é apagada em até 6 h.
- **Privacidade (LGPD):** política publicada, aviso de projeto de demonstração e exclusão imediata da conta com todos os dados.

## Stack e decisões técnicas

| Camada | Tecnologia |
|---|---|
| API | **Go 1.24**: `net/http` (roteador nativo com métodos e curingas), `database/sql` + `lib/pq` |
| Banco | **PostgreSQL 16**, com migrations versionadas embutidas no binário |
| Front-end | **React 19 + TypeScript + Vite**, React Router |
| Infra | **Docker** multi-stage (imagem final *distroless*, usuário não-root), **Render** + **Neon** |
| Qualidade | **GitHub Actions**: `gofmt`, `go vet`, testes com `-race` contra Postgres real, lint e testes (Vitest) do front, **testes ponta a ponta com Playwright** (com acessibilidade via axe e verificação de CSP), build da imagem. Dependabot semanal |

Pontos que valem uma conversa:

- **Isolamento entre empresas na camada de dados.** Toda query de negócio em `internal/store` recebe `org_id` do token JWT, nunca do corpo da requisição. Há um teste de integração específico que tenta ler, editar e mudar o status de ordens de outra empresa, além de usar o cliente de outra empresa ao abrir uma OS.
- **Numeração sequencial por empresa sem condição de corrida.** `UPDATE organizations SET next_order_number = next_order_number + 1 ... RETURNING` trava a linha da empresa dentro da transação. O teste dispara 15 criações concorrentes e confere que a sequência sai 1..15, sem repetição nem buraco.
- **Mudança de status com `SELECT ... FOR UPDATE`**, para duas pessoas não moverem a mesma ordem por caminhos incompatíveis ao mesmo tempo.
- **Máquina de estados isolada no pacote `domain`**, sem banco nem HTTP, com teste que garante que qualquer status alcança um estado final.
- **Segurança:** senhas com PBKDF2-SHA256 (210 mil iterações, salt por usuário, custo guardado no hash) e JWT HS256 com header fixo, o que bloqueia o ataque `alg: none`. Também há comparação em tempo constante e rate limit por IP no login e no link público, com o IP real resolvido atrás da Cloudflare e do proxy do Render sem aceitar `X-Forwarded-For` falsificado. Completam a lista: login com tempo de resposta igual para e-mail existente e inexistente, Content-Security-Policy e HSTS, limite de tamanho do body e `DisallowUnknownFields`.
- **Auditoria de valores:** toda mudança de valor de uma OS vira um evento no histórico interno (valor anterior, novo e autor), e uma OS entregue ou cancelada não aceita mais alterações.
- **Poucas dependências:** a API usa só a biblioteca padrão do Go mais o driver do Postgres.
- **Um único deploy:** o build do React vai para dentro do binário Go via `go:embed`. Sem CORS e sem dois serviços para manter.
- **Paginação por cursor** `(created_at, id)` com índice próprio: a primeira página lê 51 linhas em 0,4 ms mesmo com 5 mil ordens, e as páginas não se embaralham quando entram ordens novas.
- **Operação:** logs estruturados em JSON (`slog`), `/healthz` que testa o banco, *graceful shutdown*, retentativa de conexão para o banco serverless acordar, compressão gzip e [runbook](docs/06-operacao.md) com backup e restauração testados.

### Números medidos

Teste de carga com **5 mil ordens** numa empresa e 10 requisições simultâneas (`go run ./cmd/loadtest`; local, 2 CPUs; ver [relatório](docs/sprints/sprint-2.md)):

| Cenário | p50 | p95 |
|---|---|---|
| Painel (1ª página) | 9 ms | 21 ms |
| Busca por cliente | 41 ms | 64 ms |
| Indicadores | 20 ms | 37 ms |
| Link público | 6 ms | 16 ms |

Lighthouse: **99 a 100** em desempenho, **100** em acessibilidade e **100** em boas práticas nas telas públicas.

## Documentação de engenharia

A pasta [`docs/`](docs/README.md) reúne visão e escopo, requisitos com critérios de aceite, arquitetura e decisões (ADRs), estratégia de testes com matriz de rastreabilidade, defeitos e riscos, backlog, runbook de operação e o relatório de cada sprint.

## Estrutura

```
backend/
  cmd/api/             main: config, migrations, limpeza das demos, servidor HTTP
  cmd/loadtest/        teste de carga (só stdlib)
  internal/domain/     entidades, máquina de estados, erros de domínio
  internal/store/      todo o SQL (multi-tenant por org_id)
  internal/httpapi/    rotas, middlewares, handlers + testes de integração
  internal/auth/       JWT HS256 e hash PBKDF2
  internal/database/   conexão e migrations (migrations/*.sql)
  internal/seed/       demos descartáveis por visitante
  web/                 front compilado embutido via go:embed
frontend/src/
  pages/               Login/Cadastro, Painel, Nova OS, Detalhe, Acompanhar, Conta, Privacidade
  components/          AppShell, Timeline, componentes de UI
  api.ts               cliente HTTP tipado
frontend/e2e/          testes ponta a ponta (Playwright + axe)
```

## API

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/api/auth/register` | Cria empresa + usuário dono e devolve o token |
| `POST` | `/api/auth/login` | Login |
| `POST` | `/api/demo` | Cria uma assistência demo só para quem pediu e devolve o token |
| `GET` | `/api/me` | Usuário logado |
| `DELETE` | `/api/account` | Exclui a empresa e todos os dados (pede senha e o nome da empresa) |
| `GET` | `/api/orders?status=&q=&open=true&limit=&cursor=` | Lista e filtra ordens, paginada: `{"items": [...], "next_cursor": "..."}` |
| `POST` | `/api/orders` | Abre ordem (cliente existente ou novo) |
| `GET` | `/api/orders/{id}` | Detalhe com histórico |
| `PATCH` | `/api/orders/{id}` | Diagnóstico e valor (`409` se a OS já foi finalizada; mudança de valor fica no histórico) |
| `POST` | `/api/orders/{id}/status` | Muda status (`409` se a transição não for permitida) |
| `GET` | `/api/stats` | Indicadores do painel |
| `GET` / `POST` | `/api/customers` | Busca e cria clientes |
| `GET` | `/api/public/orders/{code}` | Acompanhamento público (sem login) |
| `GET` | `/healthz` | Saúde da aplicação e do banco |

Os erros seguem um formato único: `{"error": {"code": "validation", "message": "...", "fields": {"device": "obrigatório"}}}`.

## Rodando localmente

Com Docker (igual à produção):

```bash
docker compose up --build
# http://localhost:8080 → "Entrar na conta demo"
```

Em modo desenvolvimento (hot reload no front):

```bash
make db        # Postgres no Docker
make dev-api   # API na porta 8080
make dev-web   # Vite na 5173, com proxy de /api para a 8080
make test      # testes unitários + integração do backend
cd frontend && npm test   # testes do front
make e2e       # testes ponta a ponta (com o sistema rodando na 8080)
```

## Deploy (Render + Neon, gratuito)

1. Crie um banco em [neon.tech](https://neon.tech) e copie a *connection string*, que termina em `?sslmode=require`.
2. No [Render](https://render.com), escolha **New → Blueprint** e aponte para este repositório. O `render.yaml` já configura o serviço Docker, o health check e gera o `JWT_SECRET`.
3. Cole a string do Neon em `DATABASE_URL` e faça o deploy. As migrations rodam sozinhas na subida.
4. Confira no log do Render se o campo `ip` mostra o seu IP público. O `render.yaml` define `TRUSTED_PROXY_HOPS=2` (Cloudflare + proxy do Render); ver o [ADR-09](docs/03-arquitetura.md#adr-09-ip-do-cliente-atrás-de-proxies).

Variáveis de ambiente, backup e o que fazer quando algo dá errado: [docs/06-operacao.md](docs/06-operacao.md).

## Próximos passos

- Usuários técnicos com permissões diferentes do dono (o campo `role` já existe no banco)
- Envio automático de WhatsApp a cada mudança de status (API oficial do WhatsApp Business)
- Pagamento do orçamento via Pix no link do cliente
- Fotos do aparelho na entrada (upload para S3/R2)

---

Feito por **Dantas**: [LinkedIn](https://linkedin.com/in/SEU-USUARIO) · [Portfólio](https://SEU-USUARIO.github.io)
