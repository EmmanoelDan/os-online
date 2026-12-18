# 6. Operação (runbook)

> Versão 0.1 · 17/12/2026 · O que fazer para colocar no ar, manter e recuperar o OS Online.

## 6.1 Variáveis de ambiente

| Variável | Obrigatória | Padrão | Para que serve |
|---|---|---|---|
| `DATABASE_URL` | sim | — | Conexão com o Postgres. No Neon termina em `?sslmode=require` |
| `JWT_SECRET` | sim | — | Assina os tokens de sessão. Mínimo de 32 caracteres; o Render gera sozinho |
| `PORT` | não | `8080` | Porta HTTP (o Render define) |
| `TOKEN_TTL` | não | `24h` | Validade da sessão |
| `TRUSTED_PROXY_HOPS` | não | `0` | Quantos proxies confiáveis existem na frente da aplicação. **No Render é `2`** ([ADR-09](03-arquitetura.md#adr-09-ip-do-cliente-atrás-de-proxies)) |
| `SEED_DEMO` | não | `false` | Habilita o botão "Entrar na conta demo" (`POST /api/demo`) |
| `DEMO_TTL` | não | `6h` | Depois desse tempo a demo de um visitante é apagada |
| `DEMO_MAX_ACTIVE` | não | `200` | Máximo de demos ao mesmo tempo; acima disso as mais antigas são apagadas |
| `PASSWORD_ITERATIONS` | não | `210000` | Custo do PBKDF2 para senhas novas |

## 6.2 Deploy

- **Automático:** todo push na `main` dispara um deploy no Render (`autoDeploy: true` no `render.yaml`). Só faça merge com o CI verde.
- **Migrations:** rodam sozinhas na subida, em ordem e em transação. Não existe migration "de volta" ([ADR-07](03-arquitetura.md#adr-07-migrations-próprias-embutidas-no-binário)): uma migration nova precisa ser compatível com a versão anterior do código, porque o rollback do Render volta o código, mas não o banco.
- **Rollback:** no Render, *Events* → deploy anterior → *Rollback*.

### Conferir depois de cada deploy

- [ ] `GET /healthz` responde `{"status":"ok","database":"up"}`.
- [ ] No log, as linhas `migration aplicada` (se houve migration nova) e `servidor no ar`.
- [ ] O campo `ip` do log mostra o IP público de quem acessou, e não um IP da Cloudflare nem um interno `10.x` (ADR-09).
- [ ] "Entrar na conta demo" funciona e o console do navegador não mostra violação de CSP.

## 6.3 Backup e restauração

### As três camadas

| Camada | Cobre | Como |
|---|---|---|
| **1. Restauração instantânea do Neon** | Erros das **últimas 6 horas** (ex.: uma migration ou um `DELETE` errado) | No console do Neon: *Restore*. No plano gratuito a janela é de 6 h, limitada a 1 GB de alterações ([documentação do Neon](https://neon.com/docs/postgres/backup-restore/history-window)) |
| **2. Snapshot manual do Neon** | Um ponto conhecido, ex.: antes de uma migration arriscada | Console do Neon → *Snapshots*. O plano gratuito permite 1 |
| **3. `pg_dump` semanal** | Qualquer coisa mais antiga que 6 horas | Abaixo |

### Fazer o backup (semanal)

```bash
# Use a connection string do Neon; o dump fica só na sua máquina.
pg_dump -Fc --no-owner --no-privileges "$DATABASE_URL" -f osonline-$(date +%F).dump
gpg -c osonline-$(date +%F).dump && rm osonline-$(date +%F).dump    # criptografa com senha
```

- Guarde as **4 últimas** semanas e apague as mais antigas.
- **Nunca** coloque o dump no repositório, em artefato do GitHub Actions ou em pasta compartilhada: ele contém nome e telefone de clientes (LGPD).

### Restaurar

1. **Restaure numa base nova, nunca por cima da de produção.** No Neon: crie uma *branch* nova (ou um banco novo).
2. Restaure:
   ```bash
   gpg -d osonline-AAAA-MM-DD.dump.gpg > restore.dump
   pg_restore --no-owner --no-privileges -d "$URL_DA_BASE_NOVA" restore.dump
   ```
3. Confira se as contagens fazem sentido:
   ```sql
   SELECT (SELECT count(*) FROM organizations) AS empresas,
          (SELECT count(*) FROM service_orders) AS ordens,
          (SELECT string_agg(version, ', ' ORDER BY version) FROM schema_migrations) AS migrations;
   ```
4. Aponte o `DATABASE_URL` do Render para a base nova e faça o redeploy.
5. Confira a lista de 6.2.

### Teste de restauração

| Data | Base | Resultado |
|---|---|---|
| 17/12/2026 | Local, com 38 empresas e 5.669 ordens | Dump de 900 KB em 0,16 s; restauração em 0,18 s. **Contagens idênticas** em todas as tabelas e **checksum idêntico** de id, status e valor das 5.669 ordens. A aplicação subiu na base restaurada (`/healthz` ok, login ok) sem reaplicar migrations |

Repita o teste a cada 6 meses, ou depois de mudar a forma de fazer backup.

## 6.4 Quando algo dá errado

| Sintoma | Primeiro passo | Causa provável e correção |
|---|---|---|
| Primeiro acesso demora uns 30 s | Nenhum | O plano gratuito do Render hiberna depois de 15 min parado. Esperado ([ADR-08](03-arquitetura.md#adr-08-render--neon-no-plano-gratuito)) |
| `/healthz` responde `database: down` | Status do Neon e a `DATABASE_URL` | Banco suspenso ou credencial trocada. A aplicação tenta conectar 5 vezes na subida |
| Usuários reais recebem "Muitas tentativas" | Campo `ip` no log | Se todos aparecem com o mesmo IP, o `TRUSTED_PROXY_HOPS` está errado para a infraestrutura atual (ADR-09) |
| Banco perto do limite do plano gratuito | `SELECT count(*) FROM organizations WHERE is_demo;` | Muitas demos: reduzir `DEMO_MAX_ACTIVE` ou `DEMO_TTL`. A limpeza roda a cada 10 min |
| Suspeita de vazamento do `JWT_SECRET` | Gere outro no Render e faça o redeploy | Todo mundo é deslogado (os tokens antigos deixam de valer). É o efeito esperado |
| Erro 500 | `level=ERROR` no log, com a rota | O handler nunca expõe o erro interno ao usuário; o detalhe está só no log |

## 6.5 Rotina

| Quando | O quê |
|---|---|
| Semanal (segunda) | Revisar os PRs do Dependabot (o CI com E2E diz se é seguro); fazer o `pg_dump` |
| Mensal | Rodar o teste de carga contra produção com concorrência baixa (`-concurrency 2`) e anotar em `04-qualidade.md` |
| A cada 6 meses | Teste de restauração (6.3) |
