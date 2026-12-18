# 3. Arquitetura

> Versão 0.3 · 17/12/2026 · Os diagramas usam Mermaid, que o GitHub renderiza direto na página.

## 3.1 Contexto

```mermaid
flowchart LR
    dono["Dono / técnico<br/>(navegador)"] -->|HTTPS, JWT| app
    cliente["Cliente final<br/>(celular)"] -->|HTTPS, link público| app
    dono -.->|abre wa.me com o link| wa["WhatsApp"]
    wa -.-> cliente
    app["OS Online<br/>(Render, 1 instância)"] -->|TLS, sslmode=require| db[("PostgreSQL<br/>Neon")]
    gh["GitHub Actions"] -->|deploy automático a cada push na main| app
```

O sistema não envia mensagens sozinho. Quem manda o link pelo WhatsApp é a própria loja, pelo `wa.me`. Isso mantém o custo zero e evita depender da API paga do WhatsApp.

## 3.2 Contêineres e camadas

Um único binário Go serve a API e o painel React, que vai embutido no binário via `go:embed`.

```mermaid
flowchart TB
    subgraph bin["Binário Go (imagem distroless)"]
        direction TB
        mw["Middlewares<br/>recover → log → headers de segurança → rate limit → auth"]
        h["httpapi<br/>handlers: decodifica, valida e traduz erros em HTTP"]
        d["domain<br/>entidades, máquina de estados, erros"]
        s["store<br/>todo o SQL, filtro por org_id"]
        spa["web<br/>build do React (go:embed)"]
        mw --> h --> s
        h --> d
        s --> d
        mw --> spa
    end
    s --> pg[("PostgreSQL")]
```

| Pacote | Responsabilidade | Depende de |
|---|---|---|
| `cmd/api` | Carrega a configuração, roda as migrations, a conta demo e o servidor HTTP | todos |
| `internal/domain` | Regras puras: status e transições, tipos, erros de domínio | nada |
| `internal/store` | Persistência; **único lugar com SQL**; garante RN01, RN02 e RN03 | `domain` |
| `internal/httpapi` | Rotas, middlewares e mapeamento de erros para HTTP | `store`, `domain`, `auth` |
| `internal/auth` | Emissão e validação do JWT, hash de senha | stdlib |
| `internal/database` | Conexão com retentativa e migrations embutidas | `lib/pq` |
| `internal/seed` | Conta demo | `store` |
| `frontend/` | SPA React; fala só com `/api` | — |

**Regra de dependência:** `domain` não importa nada do projeto. Por isso a máquina de estados é testada sem banco e sem HTTP.

## 3.3 Modelo de dados

```mermaid
erDiagram
    organizations ||--o{ users : "tem"
    organizations ||--o{ customers : "tem"
    organizations ||--o{ service_orders : "tem"
    customers ||--o{ service_orders : "é dono de"
    service_orders ||--o{ order_events : "histórico"
    users |o--o{ order_events : "autor"

    organizations {
        uuid id PK
        text name
        bool is_demo
        int next_order_number "contador por empresa"
    }
    users {
        uuid id PK
        uuid org_id FK
        text email "único em lower()"
        text password_hash "pbkdf2_sha256$iter$salt$hash"
        text role "owner | technician"
    }
    customers {
        uuid id PK
        uuid org_id FK
        text name
        text phone
    }
    service_orders {
        uuid id PK
        uuid org_id FK
        int number "único por org"
        uuid customer_id FK
        text status
        bigint price_cents ">= 0"
        text tracking_code "único global"
    }
    order_events {
        bigint id PK
        uuid order_id FK
        text status
        text note "visível ao cliente"
        uuid author_id FK "nulo se o usuário sair"
    }
```

Os valores em dinheiro são guardados em **centavos (inteiro)** para evitar erro de arredondamento de ponto flutuante.

## 3.4 Ciclo de vida da OS

```mermaid
stateDiagram-v2
    [*] --> recebido
    recebido --> em_analise
    recebido --> cancelado
    em_analise --> aguardando_aprovacao
    em_analise --> em_reparo : reparo sem orçamento
    em_analise --> cancelado
    aguardando_aprovacao --> em_reparo : cliente aprovou
    aguardando_aprovacao --> cancelado : cliente recusou
    em_reparo --> pronto
    pronto --> entregue
    entregue --> [*]
    cancelado --> [*]
```

## 3.5 Fluxo de uma mudança de status

```mermaid
sequenceDiagram
    participant UI as Painel React
    participant API as httpapi
    participant ST as store
    participant DB as PostgreSQL
    UI->>API: POST /api/orders/{id}/status {status, note}
    API->>API: valida token e extrai org_id
    API->>ST: ChangeStatus(org_id, id, autor, status, note)
    ST->>DB: BEGIN; SELECT status ... WHERE id AND org_id FOR UPDATE
    alt não encontrada ou de outra empresa
        ST-->>API: ErrNotFound → 404
    else transição inválida
        ST-->>API: ErrInvalidTransition → 409
    else ok
        ST->>DB: UPDATE status; INSERT order_events; COMMIT
        ST-->>API: OS atualizada com histórico
        API-->>UI: 200
    end
```

O `FOR UPDATE` trava a linha da OS até o fim da transação. Se duas pessoas tentarem mover a mesma OS ao mesmo tempo, a segunda espera, lê o status já atualizado e tem a transição validada de novo.

## Decisões de arquitetura (ADRs)

Formato curto: contexto, decisão e consequências.

### ADR-01: Monolito com o front embutido no binário
- **Contexto:** um único desenvolvedor e hospedagem gratuita.
- **Decisão:** o build do React é embutido no binário Go; um só serviço no Render.
- **Consequências:** ➕ um deploy, sem CORS, sem versões dessincronizadas entre front e API. ➖ Qualquer mudança no front exige rebuild da imagem inteira; não dá para escalar front e API separadamente (não é necessário).

### ADR-02: Multi-tenant por coluna `org_id`
- **Contexto:** muitas assistências pequenas, com poucos dados cada.
- **Decisão:** tabelas compartilhadas, com `org_id` em toda tabela de negócio e filtro obrigatório na camada `store`.
- **Alternativas descartadas:** schema por empresa (migrations N vezes) e banco por empresa (custo).
- **Consequências:** ➕ simples e barato. ➖ Esquecer o filtro em uma consulta vaza dados; por isso existe um teste de isolamento dedicado (`TestTenantIsolation`). Evolução possível: Row Level Security do Postgres como segunda barreira.

### ADR-03: Instância única, com estado em memória
- **Contexto:** o plano gratuito tem uma instância.
- **Decisão:** o rate limit (token bucket por IP) e o agendamento do reset da demo ficam em memória.
- **Consequências:** ➖ com 2 ou mais instâncias, o limite fica multiplicado e a demo seria recriada em dobro. Gatilho para rever: escalar horizontalmente, e aí mover o rate limit para o Redis e o reset para um job agendado.

### ADR-04: Biblioteca padrão do Go + `lib/pq`, sem framework
- **Contexto:** o roteador nativo do Go 1.22+ já aceita método e curingas no padrão da rota.
- **Decisão:** usar `net/http`, `database/sql`, `log/slog` e `crypto/*` da stdlib; única dependência externa é o driver do Postgres.
- **Consequências:** ➕ menos superfície de ataque e de atualização, código fácil de ler. ➖ JWT e hash foram implementados à mão; por isso têm testes específicos contra adulteração, `alg: none` e expiração.

### ADR-05: JWT sem estado no servidor
- **Decisão:** token HS256 com validade de 24 h, enviado no header `Authorization`.
- **Consequências:** ➕ nenhuma tabela de sessão. ➖ Não há logout de verdade nem revogação (RF03, RNF06). Se surgirem papéis e permissões (RF06), avaliar sessão no servidor ou um token de refresh curto.

### ADR-06: PBKDF2-SHA256 para senhas
- **Contexto:** argon2id e bcrypt estão fora da stdlib (`golang.org/x/crypto`); `crypto/pbkdf2` entrou na stdlib no Go 1.24.
- **Decisão:** PBKDF2-SHA256 com 210 mil iterações, e o custo gravado no próprio hash.
- **Consequências:** dá para subir as iterações no futuro sem invalidar senhas antigas: na próxima vez que o usuário entrar, a senha é regravada com o custo novo (ainda não implementado).

### ADR-07: Migrations próprias, embutidas no binário
- **Decisão:** arquivos `migrations/NNN_*.sql` aplicados em ordem na subida, cada um numa transação, registrados em `schema_migrations`.
- **Consequências:** ➕ o deploy já migra o banco. ➖ Não há migration de "volta"; reverter exige uma nova migration corretiva.

### ADR-08: Render + Neon no plano gratuito
- **Consequências:** ➕ custo zero e HTTPS automático. ➖ Hibernação após 15 minutos (primeiro acesso em cerca de 30 s); limites de armazenamento e de histórico de backup do plano gratuito (ver RNF11).

### ADR-09: IP do cliente atrás de proxies
- **Contexto:** o rate limit precisa do IP de quem fez a requisição. Atrás de proxy, esse IP chega no `X-Forwarded-For`, uma lista `cliente, proxy1, proxy2` onde **cada proxy acrescenta no final** o IP de quem se conectou a ele. Os primeiros itens são escritos pelo próprio cliente e podem ser falsificados (DEF-01). No Render, a requisição passa pela Cloudflare e depois pelo proxy do Render, então o header chega como `<o que o cliente mandou>, <IP real>, <IP da Cloudflare>`.
- **Decisão:** a variável `TRUSTED_PROXY_HOPS` diz quantos proxies confiáveis existem; o IP usado é o N-ésimo de trás para frente. O padrão é `0` (ignora o header e usa o IP da conexão), que é seguro para rodar sem proxy; no Render é `2`.
- **Consequências:** ➕ trocar o header não zera mais o limite (teste `TestRateLimitCannotBeSpoofedWithForwardedFor`). ➖ Se a infraestrutura do Render mudar o número de proxies, o valor fica errado; por isso o IP resolvido vai para o log de cada requisição (campo `ip`). **Ação depois do deploy:** acessar o sistema e conferir se o `ip` do log é o seu IP público.

### ADR-10: Demo descartável por visitante
- **Contexto:** a conta demo era uma só para todos os visitantes (R01): qualquer um podia escrever algo ofensivo que os próximos veriam, inclusive no link público.
- **Alternativas:** reset mais frequente (diminui, mas não resolve) ou moderação (inviável).
- **Decisão:** `POST /api/demo` cria uma assistência nova, marcada `is_demo`, com 12 ordens, só para quem clicou. O usuário demo tem e-mail em `.invalid` e uma senha impossível; o acesso é só pelo token devolvido. Um job a cada 10 min apaga demos com mais de `DEMO_TTL` (6 h) e mantém no máximo `DEMO_MAX_ACTIVE` (200). Por IP, no máximo 5 demos seguidas e 3 por minuto.
- **Consequências:** ➕ isolamento total entre visitantes, sem moderação; o próprio visitante pode apagar a demo. ➖ Cada clique grava cerca de 100 linhas e leva uns 100 ms localmente (mais no Neon); o limite de demos ativas protege o banco gratuito.

### ADR-11: Paginação por cursor
- **Contexto:** a lista parava em 200 itens sem aviso (DEF-05).
- **Decisão:** paginar por cursor `(created_at, id)` em ordem decrescente, com o índice `(org_id, created_at DESC, id DESC)`. O cursor é opaco para o cliente (base64).
- **Alternativa descartada:** `OFFSET`, que fica mais lento a cada página e repete ou pula itens quando entram ordens novas entre uma página e outra.
- **Consequências:** ➕ custo constante por página (51 linhas lidas em 0,4 ms com 5 mil ordens). ➖ Não dá para pular direto para a "página 7"; para um painel de trabalho, "carregar mais" é suficiente.
