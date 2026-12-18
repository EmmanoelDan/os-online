# Documentação do OS Online

| Documento | Conteúdo |
|---|---|
| [1. Visão e escopo](01-visao-e-escopo.md) | Problema, personas, o que entra e o que não entra, premissas, glossário |
| [2. Requisitos](02-requisitos.md) | 24 requisitos funcionais, 10 regras de negócio e 17 não funcionais, cada um com prioridade, status no código e critério de aceite |
| [3. Arquitetura](03-arquitetura.md) | Diagramas de contexto, camadas, dados, estados e sequência + 11 decisões de arquitetura (ADRs) |
| [4. Qualidade](04-qualidade.md) | Estratégia de testes, matriz de rastreabilidade, definição de pronto, revisão de segurança, defeitos, medições de carga e Lighthouse, riscos |
| [5. Backlog](05-backlog.md) | Critério para divulgar a v1.0 e itens priorizados por sprint |
| [6. Operação](06-operacao.md) | Variáveis de ambiente, deploy, backup e restauração testados, o que fazer quando algo dá errado |
| [Sprints](sprints/) | Relatório de cada sprint: o que mudou, testes que provam e o que ficou de fora |

## Situação em 17/12/2026 (depois da Sprint 2)

| | Total | ✅ | 🟡 | ❌ |
|---|---|---|---|---|
| Requisitos funcionais | 24 | 15 | 1 | 8 |
| Regras de negócio | 10 | 10 | 0 | 0 |
| Requisitos não funcionais | 17 | 15 | 2 | 0 |

- **Defeitos:** os 8 da auditoria e os 4 encontrados pelos testes novos estão corrigidos ([Sprint 1](sprints/sprint-1.md), [Sprint 2](sprints/sprint-2.md)).
- **O que falta é opcional para a v1.0:** os ❌ são funcionalidades marcadas como S/C (recuperar senha, editar cliente, técnicos com papéis...).
- **Os 🟡 são riscos aceitos e documentados:** logout só no navegador (RF03, RNF06) e ausência de captura de erros em produção (RNF16).

**Critério para divulgar ([5.1](05-backlog.md#51-critério-para-divulgar-v10)):** só falta colocar no ar e fazer as conferências pós-deploy.

O projeto **ainda não está pronto para divulgar**. O critério está em [5.1](05-backlog.md#51-critério-para-divulgar-v10).

## Como manter estes documentos

- Os IDs (`RF`, `RN`, `RNF`, `DEF`, `R`, `ADR`) **nunca são reaproveitados**. Um requisito descartado fica marcado como **W** (não agora) em vez de ser apagado.
- Toda mudança de comportamento atualiza o status do requisito no mesmo pull request.
- Uma decisão nova de arquitetura vira um ADR novo; um ADR antigo não é editado, e sim substituído ("Substituído por ADR-NN").
