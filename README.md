# OS Online

**Gestão de ordens de serviço para assistências técnicas**: abertura da OS, diagnóstico, orçamento, reparo e entrega, com um **link público** para o cliente acompanhar o reparo sem ligar para a loja.

[![CI](https://github.com/SEU-USUARIO/os-online/actions/workflows/ci.yml/badge.svg)](https://github.com/SEU-USUARIO/os-online/actions/workflows/ci.yml)

🔗 **Demo:** https://os-online.onrender.com (clique em *Entrar na conta demo*)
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
- **Conta demo** recriada automaticamente a cada 6 h com dados realistas.

## Stack e decisões técnicas

| Camada | Tecnologia |
|---|---|
| API | **Go 1.24**: `net/http` (roteador nativo com métodos e curingas), `database/sql` + `lib/pq` |
| Banco | **PostgreSQL 16**, com migrations versionadas embutidas no binário |
| Front-end | **React 19 + TypeScript + Vite**, React Router |
| Infra | **Docker** multi-stage (imagem final *distroless*, usuário não-root), **Render** + **Neon** |
| Qualidade | **GitHub Actions**: `gofmt`, `go vet`, testes com `-race` contra Postgres real, lint, testes (Vitest) e build do front, build da imagem |

Pontos que valem uma conversa:

- **Isolamento entre empresas na camada de dados.** Toda query de negócio em `internal/store` recebe `org_id` do token JWT, nunca do corpo da requisição. Há um teste de integração específico que tenta ler, editar e mudar o status de ordens de outra empresa, além de usar o cliente de outra empresa ao abrir uma OS.
- **Numeração sequencial por empresa sem condição de corrida.** `UPDATE organizations SET next_order_number = next_order_number + 1 ... RETURNING` trava a linha da empresa dentro da transação. O teste dispara 15 criações concorrentes e confere que a sequência sai 1..15, sem repetição nem buraco.
- **Mudança de status com `SELECT ... FOR UPDATE`**, para duas pessoas não moverem a mesma ordem por caminhos incompatíveis ao mesmo tempo.
- **Máquina de estados isolada no pacote `domain`**, sem banco nem HTTP, com teste que garante que qualquer status alcança um estado final.
- **Segurança:** senhas com PBKDF2-SHA256 (210 mil iterações, salt por usuário, custo guardado no hash) e JWT HS256 com header fixo, o que bloqueia o ataque `alg: none`. Também há comparação em tempo constante e rate limit por IP no login e no link público, com o IP real resolvido atrás da Cloudflare e do proxy do Render sem aceitar `X-Forwarded-For` falsificado. Completam a lista: login com tempo de resposta igual para e-mail existente e inexistente, Content-Security-Policy e HSTS, limite de tamanho do body e `DisallowUnknownFields`.
- **Auditoria de valores:** toda mudança de valor de uma OS vira um evento no histórico interno (valor anterior, novo e autor), e uma OS entregue ou cancelada não aceita mais alterações.
- **Poucas dependências:** a API usa só a biblioteca padrão do Go mais o driver do Postgres.
- **Um único deploy:** o build do React vai para dentro do binário Go via `go:embed`. Sem CORS e sem dois serviços para manter.
- **Operação:** logs estruturados em JSON (`slog`), `/healthz` que testa o banco, *graceful shutdown* e retentativa de conexão para o banco serverless acordar.

## Documentação de engenharia

A pasta [`docs/`](docs/README.md) reúne visão e escopo, requisitos com critérios de aceite, arquitetura e decisões (ADRs), estratégia de testes com matriz de rastreabilidade, defeitos conhecidos e o backlog até a v1.0.

## Estrutura

```
backend/
  cmd/api/             main: config, migrations, seed, servidor HTTP
  internal/domain/     entidades, máquina de estados, erros de domínio
  internal/store/      todo o SQL (multi-tenant por org_id)
  internal/httpapi/    rotas, middlewares, handlers + testes de integração
  internal/auth/       JWT HS256 e hash PBKDF2
  internal/database/   conexão e migrations (migrations/*.sql)
  internal/seed/       conta demo
  web/                 front compilado embutido via go:embed
frontend/src/
  pages/               Login/Cadastro, Painel, Nova OS, Detalhe, Acompanhar
  components/          AppShell, Timeline, componentes de UI
  api.ts               cliente HTTP tipado
```

## API

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/api/auth/register` | Cria empresa + usuário dono e devolve o token |
| `POST` | `/api/auth/login` | Login |
| `GET` | `/api/me` | Usuário logado |
| `GET` | `/api/orders?status=&q=&open=true` | Lista e filtra ordens |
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
# http://localhost:8080 → "Entrar na conta demo" (demo@osonline.dev / demo1234)
```

Em modo desenvolvimento (hot reload no front):

```bash
make db        # Postgres no Docker
make dev-api   # API na porta 8080
make dev-web   # Vite na 5173, com proxy de /api para a 8080
make test      # testes unitários + integração do backend
cd frontend && npm test   # testes do front
```

## Deploy (Render + Neon, gratuito)

1. Crie um banco em [neon.tech](https://neon.tech) e copie a *connection string*, que termina em `?sslmode=require`.
2. No [Render](https://render.com), escolha **New → Blueprint** e aponte para este repositório. O `render.yaml` já configura o serviço Docker, o health check e gera o `JWT_SECRET`.
3. Cole a string do Neon em `DATABASE_URL` e faça o deploy. As migrations e a conta demo rodam sozinhas na subida.
4. Confira no log do Render se o campo `ip` mostra o seu IP público. O `render.yaml` define `TRUSTED_PROXY_HOPS=2` (Cloudflare + proxy do Render); ver o [ADR-09](docs/03-arquitetura.md#adr-09-ip-do-cliente-atrás-de-proxies).

## Próximos passos

- Usuários técnicos com permissões diferentes do dono (o campo `role` já existe no banco)
- Envio automático de WhatsApp a cada mudança de status (API oficial do WhatsApp Business)
- Pagamento do orçamento via Pix no link do cliente
- Fotos do aparelho na entrada (upload para S3/R2)

---

Feito por **Dantas**: [LinkedIn](https://linkedin.com/in/SEU-USUARIO) · [Portfólio](https://SEU-USUARIO.github.io)
