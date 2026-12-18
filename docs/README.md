# Documentação do OS Online

| Documento | Conteúdo |
|---|---|
| [1. Visão e escopo](01-visao-e-escopo.md) | Problema, personas, o que entra e o que não entra, premissas, glossário |
| [2. Requisitos](02-requisitos.md) | 24 requisitos funcionais, 10 regras de negócio e 17 não funcionais, cada um com prioridade, status no código e critério de aceite |
| [3. Arquitetura](03-arquitetura.md) | Diagramas de contexto, camadas, dados, estados e sequência + 8 decisões de arquitetura (ADRs) |
| [4. Qualidade](04-qualidade.md) | Estratégia de testes, matriz de rastreabilidade, definição de pronto, revisão de segurança, defeitos e riscos |
| [5. Backlog](05-backlog.md) | Critério para divulgar a v1.0 e itens priorizados por sprint |

## Situação em 17/12/2026

| | Total | ✅ | 🟡 | ❌ |
|---|---|---|---|---|
| Requisitos funcionais | 24 | 9 | 6 | 9 |
| Regras de negócio | 10 | 8 | 1 | 1 |
| Requisitos não funcionais | 17 | 7 | 6 | 4 |

**8 defeitos abertos** (2 de severidade alta), todos com passo a passo para reproduzir em [4.5](04-qualidade.md#45-defeitos-encontrados).

O projeto **ainda não está pronto para divulgar**. O critério está em [5.1](05-backlog.md#51-critério-para-divulgar-v10).

## Como manter estes documentos

- Os IDs (`RF`, `RN`, `RNF`, `DEF`, `R`, `ADR`) **nunca são reaproveitados**. Um requisito descartado fica marcado como **W** (não agora) em vez de ser apagado.
- Toda mudança de comportamento atualiza o status do requisito no mesmo pull request.
- Uma decisão nova de arquitetura vira um ADR novo; um ADR antigo não é editado, e sim substituído ("Substituído por ADR-NN").
