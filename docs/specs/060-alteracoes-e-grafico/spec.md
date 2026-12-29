# Spec 060 — Alterações por ano em mais contratos e gráfico menos repetitivo

## Tipo
[ ] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Mostrar a tabela "Alterações por ano" também nos contratos com ficha oficial já lida cujo valor original
publicado já é o valor na assinatura, e reduzir a repetição de texto no gráfico, na tabela e na frase da
seção "Assinado e pago por ano".

Em produção desde 29/12/2026 (`3a515d4`). 384 contratos ganharam a tabela de alterações por ano. Os totais
não mudaram: 57.660 contratos e R$ 37.717.739.826,28.

## Contexto
Na spec 059, a tabela "Alterações por ano" aparecia só quando o valor na assinatura havia sido corrigido
(`mart_contrato_assinatura`). Contratos com muitas alterações em que o original publicado já estava certo —
como o 2021CT001654, com R$ 7.268.340,00 na assinatura e R$ 48.152.525,81 em alterações — ficavam sem a
tabela.

Na seção "Assinado e pago por ano" da empresa e do órgão, empresas com muitos anos sem contrato novo ou sem
pagamento repetiam "sem contrato novo" e "nenhum encontrado" na vertical em cada ano do gráfico e em cada
linha da tabela.

## Regras que não mudam
1. O total do site, os totais por ano, o equivalente a 12 meses, a manchete e os destaques: 57.660 contratos
   e R$ 37.717.739.826,28.
2. Nenhum contrato muda de valor na soma, valor na assinatura, prazo confirmado, equivalente a 12 meses,
   marca de prorrogado nem avisos.
3. Nenhuma coluna do banco, campo da API ou coluna do CSV é apagada nem renomeada; campo novo entra no fim.
4. A API publicada antes desta entrega continua funcionando com as tabelas novas.
5. Contratos em dúvida ("não trocados") continuam sem a tabela de alterações por ano.

## Requirements (EARS)

### Alterações por ano em mais contratos
- R1: THE SYSTEM SHALL incluir as alterações da ficha oficial também nos contratos já lidos em que:
  1. o original publicado é o valor na assinatura (resultado `certo`);
  2. há pelo menos uma alteração aplicada de valor ou de prazo;
  3. a conta fecha no centavo: valor na assinatura mostrado na página + soma das alterações = valor
     atualizado mostrado na página;
  4. o contrato não conta pelo empenhado nem pelo total lido no documento.
- R2: Essas linhas são gravadas no arquivo gerado pelo `ingest gerar-assinatura`, com fonte e data da
  leitura, sem edição manual, e servem só para mostrar as alterações — não entram em
  `int_conferencia_registro` nem alteram prazo, equivalente, prorrogação ou avisos em `mart_contrato`.
- R3: IF a fonte mudar o valor atualizado ou o original depois da leitura, THEN a tabela deixa de aparecer
  até uma nova conferência (`fl_conta_fecha = false`).
- R4: Na página do contrato com original certo e alterações válidas, THE SYSTEM SHALL exibir a seção
  **"Alterações por ano"** no mesmo lugar e com o mesmo visual da tabela atual, sem mostrar "Como chegamos
  ao valor na assinatura", com o texto "Alterações registradas na ficha oficial depois da assinatura. Somadas
  ao valor na assinatura, dão o valor atualizado.", seguido de fonte e data da leitura, a tabela por ano
  (mesmo com alterações em um ano só) e "Ver as alterações" fechada por padrão.
- R5: Nos contratos corrigidos, nada muda na página.
- R6: Na Metodologia, ajustar a frase que restringia as alterações por ano à conta do valor na assinatura,
  informando que aparecem quando a ficha foi lida e a soma fecha, sem citar quantidade.

### Gráfico e tabela menos repetitivos
- R7: No gráfico "Assinado e pago por ano", retirar os textos na vertical e exibir um traço curto "–" na base
  no lugar da barra que falta. Quando houver traço, a legenda explica uma vez:
  "– sem contrato novo ou sem pagamento encontrado". Todos os anos continuam no eixo.
- R8: IF nenhum ano tiver pagamento encontrado, THEN o gráfico desenha só o assinado; a frase sobre pagamento
  não encontrado continua.
- R9: IF o gráfico inteiro tiver no máximo uma barra, THEN o gráfico não é exibido e a tabela basta.
- R10: Na tabela "Assinado e pago por ano", juntar em uma linha os anos seguidos sem contrato novo, sem
  contrato em vigência e sem pagamento (ex.: "2018 a 2022"). Ano com contrato em vigência ou com pagamento
  tem sempre linha própria; o ano em curso nunca é juntado.
- R11: Na frase dos anos sem contrato novo com contrato em vigência, juntar três ou mais anos seguidos
  (ex.: "De 2022 a 2025 não houve...", "De 2017 a 2019 e em 2022 não houve...").
- R12: As mudanças da seção "Assinado e pago por ano" são só de tela, sem alterar tabelas do banco nem campos
  da API.

### Não-funcionais
- R13: `dbt run` termina em até 600 segundos com os limites do Job; `dbt test`, testes da API e do site passam
  sem falha.
- R14: Em 390 px, a página não tem rolagem lateral.

## Design

### Decisões de arquitetura
| Decisão | Alternativa considerada | Motivo |
|---|---|---|
| Tipo `alteracoes` em `stg_ficha_assinatura` (e coluna `alteracoes` nos `prazo` que deram `certo`) | Novo arquivo SQL de staging separado | Mantém uma única fonte gerada por `ingest gerar-assinatura`, com fonte e data em cada linha |
| `mart_contrato` filtra `ficha.tipo <> 'alteracoes'` | Ler todas as linhas de `stg_ficha_assinatura` | Garante por construção que linhas novas não mudam prazo, equivalente nem prorrogação |
| `fl_corrigido` no fim de `mart_contrato_assinatura` | Nova tabela `mart_contrato_alteracoes_ficha` | Reaproveita `mart_contrato_alteracao_ano` e `assert_alteracao_ano_fecha`; a API antiga só lê quando `leitura.tipo == "assinatura"`, mantendo compatibilidade total |
| Campo novo `alteracoes_da_ficha` no fim de `Ficha` | Reaproveitar `conta_da_assinatura` | Preserva o contrato da API para contratos corrigidos e não mistura "Como chegamos" com contratos sem correção |

### Componentes afetados
- `ingest/internal/fichas/modelo.go`, `ingest/internal/fichas/assinatura_test.go` — emitir `tipo = 'alteracoes'` e preencher `alteracoes` nos contratos `certo` com alterações.
- `dbt/models/staging/stg_ficha_assinatura.sql` — regenerado pelo script.
- `dbt/models/marts/mart_contrato.sql`, `mart_contrato_assinatura.sql`, `mart_contrato_alteracao_ano.sql`,
  `dbt/models/marts/schema/marts_site_novo.yml` — preservar `mart_contrato`, incluir `fl_corrigido` e testes.
- `api/internal/site/tipos.go`, `assinatura.go`, `contratos.go`, `api/internal/httpapi/integration_test.go`,
  `api/webembed/templates/metodologia.html` — campo `alteracoes_da_ficha` e texto da Metodologia.
- `web/src/api-types.ts`, `web/src/tipos.ts`, `web/src/paginas/detalhes.ts`, `web/src/partes/assinatura.ts`,
  `web/src/partes/por-ano.ts`, `web/src/style.css`, `web/tests/por-ano.test.ts` — telas e testes.

## Casos de borda
- Original certo com alterações em vários anos (ex.: 2021CT001654) → mostra a seção "Alterações por ano" e "Ver as alterações".
- Original certo com alterações em um ano só (ex.: 2020CT003356) → mostra a tabela mesmo com um ano.
- Original certo só com alteração de prazo (soma zero) → mostra a tabela com as datas de prazo e total 0,00.
- Original certo com soma negativa → total com sinal de menos.
- Original certo sem alteração de valor ou prazo → não mostra a tabela.
- Atualizado que mudou depois da leitura → `fl_conta_fecha = false`, tabela deixa de aparecer.
- Contrato em dúvida (`original_alterado`), empenhado ou total lido no documento → continua sem a tabela.
- Anos parados no começo, no meio e no fim; um ano parado sozinho; ano parado com vigência; nenhum pagamento;
  pago negativo; uma barra só.

## Ver também
- [[058-valor-na-assinatura]] — leitura das fichas e `stg_ficha_assinatura`.
- [[059-assinado-e-pago-por-ano]] — seção "Assinado e pago por ano" e "Alterações por ano".
