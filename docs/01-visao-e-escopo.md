# 1. Visão e escopo

> Versão 0.1 · 17/12/2026 · Status: rascunho para revisão antes da v1.0

## 1.1 Problema

Assistências técnicas pequenas (celular, notebook, videogame, TV) controlam ordens de serviço em papel, planilha ou grupo de WhatsApp. Isso gera três dores recorrentes:

1. **O cliente liga para perguntar "já ficou pronto?"**, e o atendente para o que está fazendo para procurar a OS.
2. **Orçamento e valor final se perdem.** Não fica registrado quem aprovou, quando, nem se o valor mudou.
3. **Não há visão do dia.** Ninguém sabe rápido quantas ordens estão paradas aguardando aprovação ou prontas esperando retirada.

## 1.2 Objetivo do produto

Permitir que uma assistência registre cada aparelho recebido, conduza o reparo por um fluxo de status com regras e dê ao cliente um link para acompanhar o andamento sem precisar ligar.

## 1.3 Objetivo do projeto (portfólio)

O OS Online também é um projeto de portfólio. Ele precisa demonstrar, para quem avalia candidatos:

- backend em Go com regras de negócio testadas, concorrência tratada e isolamento entre empresas (multi-tenant);
- front-end funcional e responsivo;
- deploy real, CI e documentação de engenharia (este conjunto de documentos).

Isso cria um requisito que um produto comum não teria: **um visitante precisa conseguir testar tudo em menos de 1 minuto, sem cadastro** (ver RF24).

## 1.4 Partes interessadas e personas

| Persona | Quem é | O que precisa |
|---|---|---|
| **Dono da assistência** | Gerencia a loja, às vezes também é técnico | Visão do dia, faturamento, controle de valores |
| **Atendente / técnico** | Recebe aparelhos e faz o reparo | Abrir OS rápido no balcão, registrar diagnóstico, avançar status |
| **Cliente final** | Deixou o aparelho na loja | Saber em que etapa está, qual o orçamento, quando retirar |
| **Avaliador (recrutador ou tech lead)** | Visita o portfólio | Testar sem cadastro, ler o código e entender as decisões |

## 1.5 Escopo

### Dentro do escopo (v1.0)

- Cadastro de assistência e login
- Clientes: cadastro na abertura da OS e busca de clientes existentes
- Ordens de serviço: abertura, diagnóstico, valor, fluxo de status, histórico
- Link público de acompanhamento e envio por WhatsApp (link `wa.me`, sem API paga)
- Painel com indicadores e filtros
- Conta demo pública com dados recriados periodicamente

### Fora do escopo (v1.0)

- Emissão de nota fiscal, estoque de peças e financeiro completo
- Pagamento online (Pix): candidato para versão futura
- Envio automático de mensagens (API oficial do WhatsApp Business)
- Aplicativo móvel nativo (o painel é responsivo)
- Vários endereços ou filiais por assistência

## 1.6 Premissas e restrições

- **Custo zero de infraestrutura:** Render (plano gratuito) + Neon (Postgres gratuito). Consequência: o serviço hiberna depois de 15 minutos sem acesso, e o primeiro acesso leva cerca de 30 segundos.
- **Uma única instância da aplicação.** Algumas decisões, como o rate limit em memória, dependem disso (ver [ADR-03](03-arquitetura.md#adr-03-instância-única-com-estado-em-memória)).
- **Idioma e moeda:** português do Brasil e real (BRL).
- **Lei aplicável:** a LGPD vale assim que houver dados de clientes reais (nome e telefone). Ver RNF08.

## 1.7 Glossário

| Termo | Significado |
|---|---|
| **OS** | Ordem de serviço: o registro de um aparelho recebido para reparo |
| **Assistência / organização / tenant** | A empresa que usa o sistema. Cada uma só enxerga os próprios dados |
| **Código de acompanhamento** | 10 caracteres aleatórios que identificam a OS no link público |
| **Ordem em aberto** | OS em qualquer status que não seja `entregue` ou `cancelado` |
| **Ordem finalizada** | OS em `entregue` ou `cancelado` (estados finais) |
| **Evento** | Registro no histórico de uma OS: mudança de status, com autor, data e mensagem |
