# 2. Requisitos

> Versão 0.2 · 17/12/2026 · atualizado após a [Sprint 1](sprints/sprint-1.md)

**Como ler este documento:**
- **Prioridade (MoSCoW):** **M** = obrigatório na v1.0, **S** = deveria ter, **C** = pode ter, **W** = não agora.
- **Status no código:** ✅ implementado e testado · 🟡 implementado com ressalva (há defeito ou lacuna registrada) · ❌ não implementado.
- Os defeitos (`DEF-xx`) estão descritos em [04-qualidade.md](04-qualidade.md#45-defeitos-encontrados).

---

## 2.1 Requisitos funcionais (RF)

### Conta e acesso

| ID | Requisito | Prio | Status | Critérios de aceite |
|---|---|---|---|---|
| RF01 | Cadastrar uma assistência junto com o usuário dono | M | ✅ | Nome da assistência, nome, e-mail e senha obrigatórios; senha de 8 a 128 caracteres; e-mail já usado retorna 409; após cadastrar, o usuário já entra logado |
| RF02 | Entrar com e-mail e senha | M | ✅ | E-mail sem diferenciar maiúsculas; erro genérico ("e-mail ou senha incorretos") sem revelar se o e-mail existe |
| RF03 | Sair da conta | M | 🟡 | O token é apagado no navegador, mas continua válido no servidor até expirar (ver RNF06) |
| RF04 | Recuperar senha por e-mail | S | ❌ | Link de uso único, válido por 30 min; não revela se o e-mail existe |
| RF05 | Alterar a própria senha e o nome | S | ❌ | Exige a senha atual |
| RF06 | Convidar técnicos com papel diferente do dono | C | ❌ | O banco já tem a coluna `role` (`owner`, `technician`), mas nada a usa |

### Clientes

| ID | Requisito | Prio | Status | Critérios de aceite |
|---|---|---|---|---|
| RF07 | Cadastrar cliente (nome obrigatório; telefone e e-mail opcionais) | M | ✅ | Funciona na abertura da OS e via `POST /api/customers`. Telefone com DDD (10 a 13 dígitos), aceita máscara e é guardado só com os dígitos |
| RF08 | Buscar cliente existente ao abrir uma OS | M | ✅ | Sugestões a partir de 2 letras, por nome ou telefone; no máximo 5 sugestões |
| RF09 | Editar dados do cliente | S | ❌ | Hoje não há como corrigir um telefone digitado errado |
| RF10 | Ver o histórico de ordens de um cliente | C | ❌ | |

### Ordens de serviço

| ID | Requisito | Prio | Status | Critérios de aceite |
|---|---|---|---|---|
| RF11 | Abrir OS com cliente, aparelho, defeito relatado e valor estimado opcional | M | ✅ | Nasce em `recebido`, com número sequencial da assistência e código de acompanhamento; gera o primeiro evento |
| RF12 | Listar ordens filtrando por status, "em aberto" ou todas | M | 🟡 | A lista é cortada em 200 itens sem aviso (DEF-05) |
| RF13 | Buscar ordens por cliente, aparelho, número ou código | M | ✅ | O texto é buscado literalmente (`%` e `_` não são curinga); número aceita `#0012` ou `12` |
| RF14 | Registrar diagnóstico técnico e valor do serviço | M | ✅ | Valor aceita `1.500`, `1.500,00` e `250,5`; entrada ambígua (`1,500`) é recusada com mensagem. Respeita RN05 e RN06 |
| RF15 | Avançar o status seguindo o fluxo, com mensagem opcional para o cliente | M | ✅ | A interface só mostra os próximos status válidos; a API devolve 409 para transições inválidas; cancelar pede confirmação |
| RF16 | Ver o histórico da OS com status, data, mensagem e autor | M | ✅ | |
| RF17 | Corrigir aparelho e defeito relatado depois da abertura | S | ❌ | |
| RF18 | Gerar comprovante de entrada para imprimir (PDF) | C | ❌ | Prática comum no balcão: o cliente leva o papel com número e código |
| RF19 | Paginar listas longas | S | ❌ | Ligado ao DEF-05 |

### Cliente final

| ID | Requisito | Prio | Status | Critérios de aceite |
|---|---|---|---|---|
| RF20 | Acompanhar a OS por link público, sem login | M | ✅ | Mostra assistência, aparelho, número, status, etapas, orçamento (quando aguardando aprovação) e mensagens. Código inválido mostra mensagem amigável |
| RF21 | Enviar o link ao cliente por WhatsApp | M | ✅ | Abre `wa.me` com a mensagem pronta; não aparece quando não há telefone |
| RF22 | Cliente aprovar ou recusar o orçamento pelo link | C | ❌ | Exigiria identificar o cliente (ex.: confirmar os 4 últimos dígitos do telefone) |

### Painel e demo

| ID | Requisito | Prio | Status | Critérios de aceite |
|---|---|---|---|---|
| RF23 | Painel com indicadores: em aberto, aguardando aprovação, prontas, faturamento de 30 dias | M | ✅ | Os cartões de "aguardando" e "prontas" filtram a lista ao clicar |
| RF24 | Conta demo com um clique, recriada periodicamente | M | ✅ | Recriada na subida e a cada 6 h; faixa avisando que é a demo; 12 ordens em todos os status |

---

## 2.2 Regras de negócio (RN)

| ID | Regra | Status | Onde está garantida |
|---|---|---|---|
| RN01 | Cada assistência só lê e altera os próprios dados. O `org_id` vem sempre do token, nunca da requisição | ✅ | `internal/store`: todas as consultas filtram por `org_id` |
| RN02 | O número da OS é sequencial por assistência, começa em 1 e não repete nem pula, mesmo com aberturas simultâneas | ✅ | `UPDATE ... RETURNING` com trava de linha na transação |
| RN03 | Transições permitidas (tabela abaixo); qualquer outra é recusada | ✅ | `internal/domain/status.go` + `SELECT ... FOR UPDATE` |
| RN04 | Uma OS em reparo não pode ser cancelada (peças já foram aplicadas) | ✅ | Tabela de transições |
| RN05 | Uma OS finalizada (entregue ou cancelada) não pode ter diagnóstico nem valor alterados | ✅ | `UpdateOrder` recusa com 409 `order_finalized` (corrigido no DEF-03) |
| RN06 | Toda alteração de valor fica registrada no histórico interno, com valor anterior, novo valor e autor. Não aparece no link público | ✅ | Evento `price_change` gravado na mesma transação (corrigido no DEF-04). *Decisão:* registrar **toda** alteração, não só as posteriores ao orçamento, porque é mais simples e dá auditoria completa |
| RN07 | O link público não mostra telefone, nome do cliente, diagnóstico interno nem quem fez cada alteração | ✅ | `TrackByCode` + teste. **Atenção:** a mensagem de cada mudança de status é pública por definição, e a interface avisa isso |
| RN08 | Faturamento de 30 dias = soma do valor das OS entregues nos últimos 30 dias (data do evento de entrega) | ✅ | Depende de RN05 para não mudar retroativamente |
| RN09 | O e-mail de login é único no sistema todo, sem diferenciar maiúsculas | ✅ | Índice único em `lower(email)` |
| RN10 | O código de acompanhamento tem 10 caracteres, sem caracteres ambíguos (0/O, 1/I/L), e é único | ✅ | `newTrackingCode` + restrição `UNIQUE` |

### Tabela de transições (RN03)

| De \ Para | em_analise | aguardando_aprovacao | em_reparo | pronto | entregue | cancelado |
|---|---|---|---|---|---|---|
| **recebido** | ✅ | | | | | ✅ |
| **em_analise** | | ✅ | ✅ | | | ✅ |
| **aguardando_aprovacao** | | | ✅ | | | ✅ |
| **em_reparo** | | | | ✅ | | |
| **pronto** | | | | | ✅ | |
| **entregue / cancelado** | estados finais: nenhuma transição | | | | | |

**Ponto em aberto para decidir:** uma OS `pronto` deveria poder ser cancelada (cliente não voltou para buscar)? Hoje não pode. Lojas reais costumam ter uma regra de abandono, por exemplo após 90 dias.

---

## 2.3 Requisitos não funcionais (RNF)

| ID | Categoria | Requisito | Meta mensurável | Status |
|---|---|---|---|---|
| RNF01 | Segurança | Senhas guardadas com hash lento e salt | PBKDF2-SHA256, ≥ 210 mil iterações, salt de 16 bytes por senha | ✅ |
| RNF02 | Segurança | Sessão com expiração | JWT HS256 válido por 24 h; segredo com ≥ 32 caracteres, gerado pelo Render | ✅ |
| RNF03 | Segurança | Limitar tentativas de login e de consulta ao link público | 10 tentativas por minuto por IP no login; 60 por minuto no link público. O IP vem do proxy confiável e não pode ser falsificado ([ADR-09](03-arquitetura.md#adr-09-ip-do-cliente-atrás-de-proxies)) | ✅ |
| RNF04 | Segurança | Cabeçalhos HTTP de segurança | `nosniff`, `X-Frame-Options`, `Referrer-Policy`, `Content-Security-Policy` (só a própria origem) e `Strict-Transport-Security` (6 meses) em todas as respostas | ✅ |
| RNF05 | Segurança | Validar toda entrada no servidor | Campos desconhecidos recusados; tamanho máximo do corpo 1 MB; limites de tamanho por campo; formato de telefone | ✅ |
| RNF06 | Segurança | Proteger o token de sessão | Hoje fica no `localStorage`, que é lido por qualquer script da página; não há revogação | 🟡 risco aceito, ver R02 |
| RNF07 | Segurança | Nenhum segredo no repositório | Segredos apenas em variáveis de ambiente; `.env` no `.gitignore` | ✅ |
| RNF08 | Privacidade (LGPD) | Tratar dados pessoais de clientes finais | Política de privacidade publicada; coleta mínima (nome e telefone); forma de excluir cliente e dados | ❌ |
| RNF09 | Desempenho | Listagem e painel rápidos | p95 < 300 ms com 5 mil OS por assistência (servidor já acordado). **Ainda não medido** | ❌ |
| RNF10 | Disponibilidade | Saúde verificável e reinício limpo | `/healthz` testa o banco ✅; graceful shutdown ✅; acordar do plano gratuito em ≤ 40 s (aceito) | ✅ |
| RNF11 | Recuperação | Backup e restauração do banco | Procedimento documentado e testado uma vez | ❌ |
| RNF12 | Manutenibilidade | Qualidade garantida no CI | `gofmt`, `go vet`, testes com `-race`, testes do front (Vitest) e build Docker obrigatórios em cada push ✅; cobertura do backend ≥ 70% (hoje 76%) ✅ | ✅ |
| RNF13 | Manutenibilidade | Testes do front-end | Testes unitários das funções de formatação ✅ (Vitest, 28 casos); teste ponta a ponta do fluxo principal no CI ❌ | ❌ |
| RNF14 | Usabilidade | Funcionar no celular | Sem rolagem horizontal a partir de 360 px de largura; verificado em 390 px | ✅ |
| RNF15 | Acessibilidade | WCAG 2.1 nível AA nas telas principais | Contraste, navegação por teclado e rótulos. Base feita (rótulos, foco visível, `aria-*`), **auditoria pendente** | 🟡 |
| RNF16 | Observabilidade | Diagnosticar problemas em produção | Logs JSON estruturados com rota, status, duração e IP do cliente ✅; captura de erros e métricas ❌ | 🟡 |
| RNF17 | Portabilidade | Rodar igual em qualquer máquina | `docker compose up` sobe tudo; imagem distroless, usuário não-root | ✅ |
