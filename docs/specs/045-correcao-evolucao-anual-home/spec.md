# 045 — Correção do valor anual no gráfico da home

## Tipo
[ ] Nova feature  [ ] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

Aprovada, publicada em produção (`574e606`, PR #23) e validada em 2026-12-12.

## Resumo
O gráfico "Evolução anual do valor contratado", na home, soma cada contrato três vezes. Corrigir
para usar só o recorte "Geral".

## Contexto
Marcação: **[V]** verificado em arquivo; **[E]** estimativa; **A VERIFICAR** não confirmado.

- **[V]** `web/src/charts/home-evolucao.ts:12` pede `/api/v1/contratos-temporal?tp_recorte=Geral`.
- **[V]** O endpoint não tem esse parâmetro (`api/app/routers/contratos_temporal.py:17-31`). O
  FastAPI ignora parâmetros desconhecidos, então a resposta traz todos os recortes.
- **[V]** As linhas 18 a 23 do gráfico somam `vl_total_atual` por ano, sem filtrar o recorte.
- **[V]** `mart_contratos_temporal` é a união de três recortes: Geral, Órgão e Modalidade.
- **[V]** A página `/serie-temporal` faz certo: filtra o recorte no navegador
  (`web/src/charts/contratos-temporal.ts:106-111`).
- **[V]** O gráfico entrou nos commits `e16663f` e `6584e87`, de 2026-12-06.

## Investigação
**O fator é 3, pela leitura do código [V].** Os três modelos `int_contratos_evolucao_*` partem de
`stg_contratos`, aplicam o mesmo filtro e só mudam o agrupamento. Nenhum descarta órgão ou
modalidade nulos. A soma anual é a mesma em cada recorte, e o gráfico mostra o triplo. Falta
conferir com os dados reais (V1).

**Por que não foi percebido:** a forma da curva fica igual; só a escala muda. Os três testes de
integração do endpoint não usam `tp_recorte`.

**Efeito secundário:** a home baixa a série completa, com cerca de 10.810 linhas segundo o próprio
código da API, para desenhar um ponto por ano.

## Requirements (EARS)

### Funcionais
- REQ-1: WHEN a home exibir a evolução anual, the system SHALL somar apenas linhas do recorte
  "Geral".
- REQ-2: WHEN `/api/v1/contratos-temporal` receber `tp_recorte`, the system SHALL devolver só as
  linhas desse recorte.
- REQ-3: IF `tp_recorte` não for `Geral`, `Órgão` ou `Modalidade`, the system SHALL responder 422.
- REQ-4: WHEN `tp_recorte` não for informado, the system SHALL responder como hoje.

### Não-funcionais
- REQ-5: The system SHALL ter um teste que falhe se o gráfico voltar a somar mais de um recorte.

## Design
### Decisões de arquitetura
| Opção | Vantagens | Desvantagens |
|---|---|---|
| 1. Filtrar só no navegador | Menor mudança; corrige já | Continua baixando a série inteira |
| 2. Criar `tp_recorte` só na API | Reduz a resposta | O gráfico volta a errar se a API for anterior |
| **3. As duas (proposta)** | Corrige, reduz a resposta e protege o gráfico | Regenera `api-types.ts` |

### Componentes afetados
- `web/src/charts/evolucao-anual.ts` — novo: soma por ano, só do recorte "Geral".
- `web/src/charts/home-evolucao.ts` — usa a função acima.
- `api/app/routers/contratos_temporal.py` — parâmetro `tp_recorte`.
- `web/src/api-types.ts` — só o novo parâmetro. O arquivo já estava defasado em outras rotas;
  regenerar por inteiro fica fora desta spec.
- `api/tests/integration/test_contratos_temporal.py` e `web/tests/evolucao-anual.test.ts`.
- `web/package.json`, `README.md` e `.github/workflows/build-and-push.yml` — `npm test`, com o test
  runner do próprio Node, sem dependência nova.
- `api/app/templates/pagina_qualidade.html` — nota de correção.

### Impacto em contratos
- **API:** parâmetro opcional novo. Quem hoje envia `tp_recorte` passa a receber a resposta
  filtrada.
- **`web/src/api-types.ts`:** ganha o parâmetro `tp_recorte`.
- **Consumidores externos:** sem impacto para quem não envia o parâmetro.
- **Visível ao público:** os valores do gráfico caem para um terço.

## Critérios de aceite
- [x] Para cada ano, o gráfico mostra a soma de `vl_total_atual` do recorte "Geral".
- [x] O total de um ano na home é igual à soma dos meses em `/serie-temporal`, sem filtros (as duas
  páginas somam as mesmas linhas "Geral").
- [x] `?tp_recorte=Geral` devolve só linhas "Geral"; um valor inválido devolve 422.
- [x] Sem `tp_recorte`, a resposta é igual à anterior.
- [x] Um teste com os três recortes na entrada confirma que o gráfico soma só um.

## Casos de borda
- `tp_recorte=Geral` com `cod_unidade_gestora` → lista vazia, pois o recorte não tem órgão.
- `Órgão` na URL → aceitar com a codificação usual do acento.
- Resposta antiga em cache no navegador → o filtro local mantém o resultado certo.

## Riscos
- A queda dos valores pode parecer perda de dados. Ver D2.

## Dependências
- Nenhuma. É a única spec deste conjunto que corrige número errado em tela pública; a
  recomendação é fazê-la primeiro.

## Decisões e pendências
Ao resolver um item, trocar "Aberta" pela resposta e a data.

### Decisões do responsável
| ID | Decisão | Recomendação | Bloqueia | Situação |
|---|---|---|---|---|
| D1 | Corrigir no navegador, na API ou nos dois? | Nos dois (opção 3) | Implementação | Nos dois, 2026-12-12 |
| D2 | Avisar publicamente que os valores estavam triplicados? | Sim, uma nota curta em `/qualidade` | Deploy | Nota incluída em "Correções", 2026-12-12 |
| D3 | Fazer antes das demais specs? | Sim | Ordem do trabalho | Sim, 2026-12-12 |

### Verificações
| ID | A VERIFICAR | Como resolver | Bloqueia | Situação |
|---|---|---|---|---|
| V1 | O valor em produção é mesmo o triplo? | Comparar um ano na home com a soma dos meses em `/serie-temporal` | Não bloqueia | Sim: razão 3,0000 em todos os anos, de 2016 a 2026 (medido em 2026-12-12). Depois da correção, a soma do gráfico é igual a `valor_total_atual` de `/kpis-resumo` |

## Fora do escopo
- Mudar `mart_contratos_temporal`.
- Alterar a página `/serie-temporal`.

## Referências de código
- `dbt/models/marts/mart_contratos_temporal.sql:24-98` — união dos três recortes.
- `dbt/models/intermediate/int_contratos_evolucao_*.sql` — origem de cada recorte.
- `api/app/templates/home.html:43-49` — título e descrição do gráfico.

## Ver também
- [[007-marts-e-metricas]] — criação do mart com os três recortes.
- [[021-levantamento-outliers-valor-extremo]] — filtro de valores suspeitos.
