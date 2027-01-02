# Spec 071: troca de versão sem perder pedidos

## Tipo
[ ] Nova feature  [ ] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [x] em implementação  [ ] implementado  [ ] arquivado

Em staging desde 02/01/2027. Ainda não publicada em produção.

## Resumo
O pod que sai continua atendendo por 5 segundos, até o proxy parar de mandar pedidos a ele, e depois
termina os pedidos em andamento.

## Contexto
Em 02/01/2027, na publicação da [spec 070](../070-fornecedor-pronto-no-servidor/spec.md), um visitante
abriu uma página de fornecedor por volta de 13:53:10, esperou 8 segundos e desistiu. O último pod antigo
tinha começado a sair às 13:53:09.

## Causa
- Ao tirar um pod, o Kubernetes manda o SIGTERM e o remove da lista de endereços ao mesmo tempo. O Traefik
  recebe a lista nova um pouco depois: por padrão, ele agrupa as mudanças em intervalos de 2 segundos.
- A aplicação trata o SIGTERM, mas fechava a porta na hora. Sem pedido em andamento, o processo saía em
  seguida, e o endereço do pod deixava de existir.
- Nesse intervalo, o Traefik ainda mandava pedidos ao pod que saiu. Uns voltavam com 502; outros ficavam
  esperando uma conexão que nunca abria.

Não contribuíram:
- **Readiness:** o pod novo só recebe pedidos depois de responder em `/health`.
- **Estratégia de rollout:** com 1 ou 2 réplicas, os 25% do padrão viram nenhum pod a menos e um a mais.
  O pod antigo só sai depois de o novo estar pronto.

Havia um segundo problema: o encerramento esperava 10 segundos pelos pedidos em andamento, mas uma consulta
pode levar 15, e um CSV, 90.

E um terceiro, achado em staging já com a correção dos dois primeiros: o processo terminava de escrever a
resposta e saía com os últimos megabytes ainda no buffer do kernel. A rede do pod some com o processo, e quem
baixava o CSV inteiro devagar ficava sem o fim.

## Requirements (EARS)
- **R1.** WHEN um pod começar a sair, THE SYSTEM SHALL continuar atendendo por 5 segundos antes do SIGTERM.
- **R2.** WHEN a aplicação receber o SIGTERM, THE SYSTEM SHALL recusar conexões novas, terminar os pedidos
  em andamento por até 95 segundos e sair assim que não houver nenhum.
- **R4.** WHILE o cliente não tiver confirmado o recebimento de uma resposta já escrita, THE SYSTEM SHALL
  continuar no ar, dentro dos mesmos 95 segundos.
- **R3.** THE SYSTEM SHALL ter um `terminationGracePeriodSeconds` que cubra a pausa mais o encerramento.

## Design
| Decisão | Alternativa considerada | Motivo |
|---------|------------------------|--------|
| `preStop` com a ação `sleep` nativa | `exec` com `sleep` | A imagem não tem shell nem o comando `sleep` |
| Pausa de 5 s | 2 s | Mais que o dobro do intervalo do Traefik |
| Encerramento de 95 s: o prazo do CSV mais 5 s | Manter 10 s | Cortaria consultas lentas e CSVs |
| Ao fechar, consultar o estado da conexão até o cliente confirmar tudo | `SO_LINGER` | Qualquer sinal interrompe essa espera, e o runtime do Go usa sinais: o teste falhava uma vez em três |
| Período do pod de 110 s: 5 + 95 + 10 de folga | Padrão de 30 s | O kubelet mataria o processo no meio |

Os 110 segundos são o teto. Sem pedido em andamento, o pod sai logo depois da pausa.

## Medição
Páginas de fornecedor pelo Traefik, 20 por segundo, com 5 reinícios do deploy em cada caso:

| | Pedidos | Perdidos |
|---|---|---|
| Staging, 1 réplica, antes | 1.946 | 135 |
| Cópia, 2 réplicas, sem a correção | 3.529 | 177 |
| Cópia, 2 réplicas, com a correção | 3.899 | 0 |
| Cópia, 1 réplica, com a correção | 2.501 | 0 |
| Staging, 1 réplica, versão `2c347b5`, com um CSV de 3 MB em andamento | 2.772 | 0 |

Perdido é erro 502 ou mais de 12 segundos sem resposta. A cópia rodou no mesmo namespace, com a imagem
`89e6b18` e os manifests desta spec, e foi apagada. Ela prova R1. R2 foi testado com o binário desta spec
fora do cluster: um pedido preso no banco durante o SIGTERM terminou com 200.

Uma réplica só não esconde o problema: o pod antigo também só sai depois de o novo estar pronto.

## O que sobra
A pausa vale para os pods criados com ela. Na publicação desta spec, os pods que saem são os anteriores, e
alguns pedidos ainda podem se perder. A partir da seguinte, não.

## Fora do escopo
- Configuração do Traefik e do servidor de entrada.
- Número de réplicas e limites de CPU e memória.

## Referências de código
- `deploy/k8s/base/deployment.yaml`: R1 e R3.
- `api/cmd/api/main.go`: `servir` e `prazoEncerramento` (R2), `conexao` (R4).
- `api/cmd/api/main_test.go`: R2, R4, e R3 lendo o `deployment.yaml`.

## Ver também
- [Spec 047](../047-serving-api-go/spec.md): a API em Go.
- [Spec 069](../069-erro-de-arquivo-fora-do-cache/spec.md): outro efeito da troca de versão.
