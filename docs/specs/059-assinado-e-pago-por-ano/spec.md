# Spec 059 — Assinado e pago por ano

## Tipo
[ ] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Mostrar, na página da empresa e do órgão, o assinado e o pago de cada ano lado a lado, e dizer quando
não houve contrato novo, mas havia contrato em vigência.

Em produção desde 29/12/2026. Os totais não mudaram: 57.660 contratos e R$ 37.717.739.826,28.

## Contexto
O gráfico anual da empresa e do órgão mostrava só o valor na assinatura, no ano da assinatura. Um ano sem
contrato novo aparecia como "0", e parecia que não havia contrato.

Exemplo, raiz de CNPJ 01.645.738: o gráfico mostrava 0 de 2022 a 2025. Mas o 2021CT000206, assinado em
15/12/2020, foi prorrogado e teve alterações de valor nesses anos:

| Ano | Alterações de prazo | Alterações de valor |
|---|---|---:|
| 2022 | 11/01 | 8.797.216,85 |
| 2023 | 12/01 | 7.782.114,52 |
| 2024 | 08/01 e 02/12 | 21.586.265,44 |
| 2025 | nenhuma | 575.159,20 |
| 2026 | 14/01 | −3.304.403,23 |
| **Total** | | **35.436.352,78** |

## Regras que não mudam
1. O contrato conta no ano da assinatura, pelo valor na assinatura.
2. Renovação ou aditivo com número próprio é dinheiro novo e entra na soma. Sem número próprio, muda só o
   valor atualizado, e não entra na soma nem no gráfico como assinado.
3. O total do site, os totais por ano, a manchete e os destaques: 57.660 contratos e R$ 37.717.739.826,28.
4. O empenhado nunca é somado entre anos.

## Requirements (EARS)

### Dados
- R1: THE SYSTEM SHALL ter, para cada empresa e cada órgão, uma linha por ano, do primeiro ano com contrato
  assinado ao ano em curso, sem pular nenhum, só com os contratos que entram na soma da página.
- R2: Cada linha traz o assinado em bens e serviços, o assinado em obras, a quantidade de contratos novos, a
  de contratos em vigência e o pago (spec 058).
- R3: Um contrato está em vigência em um ano quando o período de `dt_inicio` a `dt_fim_atual` (ou `dt_fim`,
  se faltar) passa por ele. No ano em curso, só conta quem já começou até a data de corte.
- R4: IF faltar o início ou o fim, o fim for antes do início ou a vigência passar de 50 anos, THEN o contrato
  não entra na contagem de vigência. Ele continua no assinado e no pago.
- R5: Contrato encerrado ou rescindido antes do prazo conta até o fim publicado: a fonte não traz a data do
  encerramento.
- R6: IF nenhum pagamento for encontrado no ano, THEN o pago é nulo, e não zero.
- R7: Contratos em vigência não são somados entre anos.
- R8: THE SYSTEM SHALL ter as alterações da ficha oficial somadas por ano, com as datas das de prazo sem
  repetir. A soma dos anos é igual, no centavo, à linha de alterações da conta.
- R9: Nenhuma coluna, campo da API ou coluna do CSV é apagada nem renomeada.

### Telas
- R10: Empresa e órgão mostram uma seção só, "Assinado e pago por ano", com duas barras por ano na mesma
  escala. O pago tem cor, textura e posição próprias.
- R11: Ano sem contrato novo mostra "sem contrato novo", e não "0". Ano sem pagamento mostra "nenhum
  encontrado".
- R12: WHEN houver ano sem contrato novo com contrato em vigência, a página lista esses anos e diz que
  prorrogação sem número próprio não conta como contrato novo. Não diz que um contrato foi renovado.
- R13: A tabela traz ano, assinado, contratos novos, contratos em vigência e pago, com total só do assinado
  e do pago.
- R14: O ano em curso aparece como incompleto, com a data do assinado e a do pago.
- R15: Pago negativo aparece com sinal e sem barra.
- R16: Em 390 px, gráfico e tabela cabem sem rolagem lateral, também com 11 anos.
- R17: Na ficha com a conta do valor na assinatura, IF as alterações forem de mais de um ano, THEN a página
  mostra "Alterações por ano" abaixo da conta, sem clicar. O texto é "alteração de prazo", como na ficha.
- R18: A página inicial diz, abaixo do gráfico por ano, que ele mostra contratos novos.
- R19: A Metodologia explica assinado, pago e em vigência, e por que os aditivos não estão no gráfico.

### Não-funcionais
- R20: `dbt run` termina em até 600 segundos com os limites do Job.
- R21: A API publicada antes desta entrega funciona com as tabelas novas.

## Design

### Decisões de arquitetura
| Decisão | Alternativa considerada | Motivo |
|---|---|---|
| Aditivos fora do gráfico | Somar aditivos por ano | O arquivo aberto traz o total aditado sem a data de cada aditivo. A data só existe na ficha, lida para parte dos contratos: o gráfico ficaria completo para uns e incompleto para outros |
| Tabelas novas, prontas no dbt | Mudar `mart_*_ano` | A API publicada lê as atuais |
| Uma regra só para empresa e órgão (`assinado_e_pago_por_ano`) | Dois modelos iguais | A regra não pode divergir |
| Vigência acima de 50 anos é inválida | Aceitar qualquer fim | São erros de digitação (fim em 2202 ou 3031), e o limite já vale para o prazo (spec 058) |
| No celular, os números ficam só na tabela | Número sobre cada barra | Com 11 anos, duas barras por ano não têm largura para números legíveis |

### Medidas (carga de 27/12/2026)
| | |
|---|---:|
| Contratos na soma sem data válida, fora da contagem de vigência | 130 |
| dos quais sem início, com fim antes do início e acima de 50 anos | 111, 11 e 8 |
| Contratos válidos ainda não iniciados | 7 |
| Encerrados, concluídos ou rescindidos com fim publicado depois do corte | 324 de 57.530 |
| Contratos em vigência em 2026 | 10.861 |
| Empresas com ano sem contrato novo, mas com vigência ou pagamento | 5.372 de 10.004 |
| Órgãos com ano sem contrato novo, mas com vigência ou pagamento | 112 de 188 |

Dos 8.222 anos de empresa sem contrato novo e com vigência, 42 dependem só de contrato já encerrado com fim
publicado depois do corte.

### Componentes afetados
- `dbt/macros/periodos.sql` — a regra da série por ano.
- `dbt/models/intermediate/int_contratos_vigencia_ano.sql` — anos de vigência de cada contrato.
- `dbt/models/marts/mart_fornecedor_assinado_pago_ano.sql`, `mart_orgao_assinado_pago_ano.sql`,
  `mart_contrato_alteracao_ano.sql`.
- `api/internal/site/` — `assinado_e_pago_por_ano` e `alteracoes_por_ano`.
- `web/src/partes/por-ano.ts`, `web/src/partes/assinatura.ts` — telas.

## Casos de borda
- Contrato de 31/12 a 30/06 → em vigência nos dois anos.
- Contrato que termina em 01/01 → em vigência também nesse ano.
- Ano sem contrato novo e sem vigência → aparece na tabela com 0 em vigência e fica fora da frase.
- Obra nos dois sistemas → conta uma vez, com os pagamentos dos dois números (spec 055).
- Alterações com soma negativa → a tabela mostra o total com sinal de menos, e a conta, "Mais as reduções".

## Fora do escopo
- Atualização mensal ([[057-atualizacao-mensal]]).
- Mudar valor na assinatura de qualquer contrato.
- Ler mais fichas para datar aditivos.

## Ver também
- [[052-site-por-pergunta]] — as páginas e o gráfico por ano.
- [[055-empenhado-e-pago-por-contrato]] — origem do pago.
- [[058-valor-na-assinatura]] — valor na assinatura e a conta da ficha.
