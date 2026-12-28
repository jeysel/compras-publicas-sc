# Spec 054 — Pagamentos por contrato

## Tipo
[x] Nova feature  [ ] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[x] draft  [ ] em implementação  [ ] implementado  [ ] arquivado

## Resumo
Trazer do Portal da Transparência quanto já foi pago em cada contrato, para
mostrar no site ao lado do valor na assinatura e do valor atual, e para conferir
as regras que tiram registros das somas.

## Contexto
Hoje o site mostra o valor contratado e avisa que não traz pagamentos. O portal
publica os documentos de pagamento em CSV, na consulta de documentos da despesa,
e o arquivo traz o número do contrato.

Levantamento com o arquivo de 1º a 24/12/2026 (100 MB, 23 colunas, 111.603 linhas):

| Vínculo | Linhas | Valor (R$ mi) |
|---|---|---|
| Contrato SIGEF (`nucontrato`) | 24.422 | 471,1 |
| Obra SICOP (`nucontratosicop`) | 5.748 | 200,3 |
| Transferência (convênio e emenda) | 802 | 309,4 |
| Sem vínculo (folha, tributos, repasses, diárias e outros) | 80.627 | 4.910,7 |

O que foi confirmado:

- **SIGEF:** 99,1% das linhas acham o contrato por unidade gestora e número. As
  outras 219 são quase todas de contratos de 2014 a 2021 que não estão na base
  usada no teste.
- **Credor:** nas linhas que casam, a raiz do documento é igual à do contratado em
  todas.
- **Valor:** o total pago é a soma de "Líquido", "Retenção" e "Estorno" (negativo).
  No contrato 2026CT008360, a soma deu R$ 583.999,96, igual ao "Valor Pago" da
  ficha no portal.
- **Regras do site:** nenhum contrato "Em edição" recebeu pagamento no mês. Entre os
  de valor atual zerado, houve um caso, de cerca de R$ 20 mil.
- **SICOP:** 273 de 487 obras casaram. A base do teste não tinha as obras recentes, e
  206 das 214 restantes são de 2025 e 2026. Falta repetir com a base de produção.

## Requirements (EARS)

### Carga
- R1: WHEN um arquivo mensal for carregado, THE SYSTEM SHALL gravar só as linhas com
  `nucontrato` ou `nucontratosicop`, somadas por mês, unidade gestora, contrato e
  tipo de pagamento, com a quantidade de documentos.
- R2: THE SYSTEM SHALL NOT gravar histórico do empenho, observações, nome nem
  documento do credor. As linhas sem contrato são só contadas.
- R3: WHEN um mês já carregado for carregado de novo, THE SYSTEM SHALL substituir o
  mês inteiro em uma única transação. Carregar duas vezes dá o mesmo resultado.
- R4: IF o arquivo tiver data fora do mês informado, coluna obrigatória ausente ou
  linha com número de colunas diferente do cabeçalho, THEN THE SYSTEM SHALL recusar a
  carga sem alterar nada.
- R5: WHEN a carga terminar, THE SYSTEM SHALL mostrar linhas lidas, linhas e valor por
  vínculo, percentual que achou o contrato e percentual em que a raiz do documento do
  credor é igual à do contratado.
- R6: THE SYSTEM SHALL ler o arquivo em fluxo, sem guardar tudo na memória.

### Modelo
- R7: THE SYSTEM SHALL calcular o pago como Líquido + Retenção + Estorno.
- R8: THE SYSTEM SHALL ligar pagamento e contrato por unidade gestora e número. Em
  contrato recadastrado, soma os pagamentos de todos os registros do grupo e os mostra
  no principal. Em obra repetida nos dois sistemas, soma os dois números.
- R9: THE SYSTEM SHALL guardar o primeiro e o último mês carregados e tratar mês
  faltante no meio do período como erro de teste.
- R10: THE SYSTEM SHALL listar, para conferência interna, contrato fora das somas por
  estar em edição ou zerado que tenha pagamento, e contrato com pago acima do valor
  atual quando o período cobre a vida toda dele. A lista não muda nenhum número.

### Tela
- R11: WHERE todos os meses desde a assinatura estiverem carregados, THE SYSTEM SHALL
  mostrar na ficha "Pago até MM/AAAA".
- R12: WHERE faltar algum mês desde a assinatura, THE SYSTEM SHALL mostrar "Pago de
  MM/AAAA a MM/AAAA" e avisar que pagamentos anteriores não estão no site.
- R13: IF não houver pagamento no período, THEN THE SYSTEM SHALL mostrar "Nenhum
  pagamento encontrado no período", sem concluir que nada foi pago.
- R14: THE SYSTEM SHALL manter o valor na assinatura como medida das somas e das
  listas. Pago nunca é somado com contratado.
- R15: THE SYSTEM SHALL aplicar aos contratos com texto omitido e de pessoa física as
  mesmas proteções de hoje.

### Não-funcionais
- R16: A carga de um mês termina em até 2 minutos e com até 256 MiB.
- R17: A carga de contratos nunca depende da carga de pagamentos.

## Design

### Decisões de arquitetura
- **Só o agregado vai para o banco.** O arquivo inteiro teria mais de 1 GB por ano,
  quase tudo sem relação com contrato, e traz pessoas físicas e texto livre. O
  agregado de dezembro tem cerca de 4.400 pares de contrato e unidade gestora. Com o
  tipo de pagamento, estimamos menos de 1,5 milhão de linhas para 11 anos.
- **Um arquivo por mês.** Um mês tem cerca de 100 MB e pode ser recarregado sozinho. O
  arquivo anual passou de 1 GB.
- **Recarga dos dois últimos meses** a cada atualização, para pegar mês incompleto.
- **Download manual**, como o de contratos. Automatizar é outra spec, e depende de o
  portal permitir.

### Componentes afetados
- `ingest`: subcomando `pagamentos --mes AAAA-MM`.
- `raw.pagamentos_contrato_mes`: mês, unidade gestora, número, sistema, tipo, valor e
  quantidade de documentos.
- dbt: staging, `mart_pagamento_contrato` e testes de reconciliação.
- API e ficha do contrato. A Metodologia passa a explicar o que é pago.

### Fases
1. **Conferência:** carregar 2026 em base local, medir o cruzamento e entregar a lista
   de R10. Sem mudar o site.
2. **Site com 2026:** ficha com o período escrito.
3. **Histórico:** meses de 2016 a 2025, se a fonte tiver o número do contrato
   preenchido nesses anos.
4. **Depois, se fizer sentido:** pago por ano na página do órgão e da empresa, sempre
   com o nome "Pago em contratos".

## Casos de borda
- O mesmo número de documento aparece em várias linhas, uma por nota de liquidação. A
  chave do documento sozinha não serve para eliminar repetição.
- Estorno pode deixar o mês negativo. É válido.
- Contrato que muda de unidade gestora: usar a do pagamento e, se não achar, a do
  empenho original. Registrar quantos caem na segunda opção.
- Valor pago maior que o atual pode ser reajuste ainda não lançado. Não é erro por si.

## Limites conhecidos
- Pagamentos com contrato foram 11% do valor do arquivo. O site não pode apresentar
  esse número como o total que o Estado pagou, nem como tudo que uma empresa recebeu:
  há fornecedores pagos sem contrato informado.
- Pago não é o mesmo que empenhado ou liquidado. Os dois continuam fora do site.

## Fora do escopo
- Folha, diárias, tributos, convênios e emendas.
- Pagamentos a pessoas físicas sem contrato.
- Download automático.

## Perguntas em aberto
1. Desde que ano o arquivo traz `nucontrato` e `nucontratosicop` preenchidos? Baixar
   janeiro de 2016 e janeiro de 2020 e medir antes da fase 3.
2. O percentual de obras que casa com a base de produção chega perto de 99%?
3. A soma de 12 arquivos mensais é igual à do arquivo anual?
4. O filtro de unidade gestora da consulta altera o CSV baixado? O arquivo analisado
   trouxe 79 unidades.

## Ver também
- [[051-modelo-dados-site-novo]] — modelo de dados
- [[052-site-por-pergunta]] — site por pergunta
