# Spec 055 — Empenhado e pago por contrato e por ano

## Tipo
[x] Nova feature  [ ] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [x] em implementação  [ ] implementado  [ ] arquivado

A prova (fase 1) está feita. A carga e o modelo existem e foram conferidos em uma cópia local da base,
com os empenhos de 2016 a 26/12/2026 e os pagamentos de 2016 a 24/12/2026. A API e as telas
estão prontas, também na cópia local, e aguardam revisão.

## Resumo
Mostrar, ao lado do valor contratado, quanto foi pago em cada contrato e quanto foi
empenhado em cada ano. O total executado é o pago. O empenhado aparece ano a ano, com o
rótulo "Empenhado no ano", e nunca é somado entre anos.

## Conceitos
Etapas da despesa pública, na Lei 4.320/1964:

- **Empenho:** reserva o orçamento para a despesa.
- **Liquidação:** confere a entrega do bem ou do serviço.
- **Pagamento:** envia o dinheiro ao credor.

O empenho pode ser feito na licitação ou no contrato e se repete a cada exercício. É o
funcionamento normal: um contrato de cinco anos tem empenhos nos cinco. Por isso, a soma dos
anos não é uma medida do contrato: a parte de um ano que não foi usada pode ser cancelada e
empenhada de novo no ano seguinte.

**Restos a pagar** são despesas empenhadas em um ano e não pagas até 31 de dezembro. O
pagamento feito depois conta no ano em que foi pago.

## Fontes, avaliadas em 28/12/2026

| Dado | Fonte | Período | Situação |
|---|---|---|---|
| Empenhado | Portal da Transparência, documentos, visão empenho | todos | Um CSV por mês. É a fonte da carga |
| Pago | Portal da Transparência, documentos, visão pagamento | todos | Um CSV por mês. É a fonte da carga |
| Empenhado | dados.sc.gov.br/dataset/empenhos | 2021 a 31/08/2026 | Um CSV por ano. Só para conferência |
| Contratos | dados.sc.gov.br/dataset/contratos | todos | A página diz que não inclui a Secretaria da Saúde: conferir antes de usar |

Os empenhos das duas fontes foram comparados em dois meses. Em janeiro de 2021 são idênticos: 10.251
linhas e o mesmo valor. Em agosto de 2026, o arquivo dos Dados Abertos tem 14.167 linhas e o do portal,
14.537: faltam 370 no primeiro.

Depois foram comparados os 66 meses de fevereiro de 2021 a julho de 2026. São idênticos em 58. Nos outros:

- **4 meses de 2021** (agosto a novembro) se compensam entre meses vizinhos. O mês do arquivo do portal é o
  contábil, e 3 linhas têm data de lançamento no mês vizinho. Os Dados Abertos usam a data.
- **4 meses de 2026** (março, abril, junho e julho) têm as mesmas linhas e o mesmo total. Muda só a ligação
  com contratos, em até R$ 134 mil por mês: a fonte corrige essa ligação meses depois.

A consulta do portal ficou sem resposta em parte do dia 28/12/2026 e depois voltou.

## Resultado da prova

Os empenhos foram comparados com a cópia completa da base de contratos, de 107.630 registros.
"Acha o contrato" quer dizer que a unidade gestora e o número são iguais.

### Empenhos ligados a contratos do SIGEF

| Ano | Linhas | Valor (R$ mi) | Contratos | Acha o contrato |
|---|---|---|---|---|
| 2021 | 30.119 | 2.038,5 | 6.519 | 100% |
| 2022 | 33.678 | 3.046,0 | 7.921 | 100% |
| 2023 | 31.013 | 2.982,4 | 7.832 | 100% |
| 2024 | 30.329 | 3.207,4 | 8.158 | 100% |
| 2025 | 37.184 | 3.853,6 | 10.398 | 100% |
| 2026, até 31/08 | 24.635 | 4.050,2 | 9.118 | 100% |

A raiz do documento do credor é igual à do contratado em todas as linhas, menos 16: 11 em
2023, 3 em 2025 e 2 em 2026. O site mostra contratos assinados desde 2016. Eles são 97,1% das
linhas em 2021 e 99,3% em 2026; as outras são de contratos mais antigos.

### Empenhos ligados a obras do SICOP

| Ano | Linhas | Valor (R$ mi) | Acha, em linhas | Acha, em valor | Com a regra da outra unidade, em linhas | Em valor |
|---|---|---|---|---|---|---|
| 2021 | 3.970 | 720,5 | 87,8% | 90,4% | 93,6% | 94,1% |
| 2022 | 6.899 | 1.822,0 | 93,9% | 93,7% | 95,8% | 96,3% |
| 2023 | 5.678 | 1.197,2 | 94,3% | 97,0% | 96,2% | 99,6% |
| 2024 | 5.594 | 2.043,0 | 98,0% | 99,0% | 99,8% | 100% |
| 2025 | 6.712 | 2.684,1 | 97,6% | 98,7% | 98,7% | 99,7% |
| 2026, até 31/08 | 4.533 | 2.220,4 | 91,9% | 79,7% | 92,9% | 92,2% |

Parte das obras é empenhada em uma unidade gestora e contratada em outra. A regra da outra
unidade (R14) usa o número da obra quando ele existe em uma só unidade da base e a raiz do
documento do credor é a mesma. O que sobra é quase todo de obras que não estão na base de
contratos.

### Empenhos sem número de contrato

| Modalidade informada | Linhas | Valor (R$ mi) |
|---|---|---|
| Licitação (pregão, concorrência, tomada de preços, convite, concurso e outras) | 164.464 | 8.059,4 |
| Dispensa e inexigibilidade | 78.216 | 8.483,4 |
| "Não aplicável" e suprimento de fundos | 484.196 | 184.032,6 |
| *Com número de contrato, para comparar* | 220.340 | 29.864,5 |

São somas de 2021 a 31/08/2026, usadas só para medir o tamanho do grupo. Por ano, as linhas com
modalidade de licitação e sem contrato:

| Ano | Linhas | Valor (R$ mi) |
|---|---|---|
| 2021 | 28.608 | 1.439,0 |
| 2022 | 28.252 | 1.460,7 |
| 2023 | 27.937 | 1.156,7 |
| 2024 | 29.872 | 1.485,5 |
| 2025 | 30.350 | 1.468,3 |
| 2026, até 31/08 | 19.445 | 1.049,2 |

O arquivo não diz quais dessas linhas são de contratos. Uma compra licitada também pode ser
feita sem contrato, só com a nota de empenho.

### Amostras do Portal da Transparência

O número do contrato já vem preenchido em 2016.

| Arquivo | Linhas | Com contrato do SIGEF | Acha | Com obra do SICOP | Acha |
|---|---|---|---|---|---|
| Pagamentos, 01/2016 | 31.894 | 31,4% | 100% | 4,3% | 73,9% |
| Pagamentos, 01/2018 | 54.497 | 28,5% | 100% | 2,0% | 85,3% |
| Pagamentos, 01/2020 | 53.741 | 20,5% | 94,5% | 1,4% | 45,8% |
| Pagamentos, 01/2022 | 49.274 | 22,7% | 91,9% | 3,2% | 97,1% |
| Empenhos, 01/2016 | 7.856 | 16,0% | 100% | 11 linhas | 72,7% |
| Empenhos, 01/2020 | 9.670 | 20,0% | 100% | 103 linhas | 91,3% |

Nos pagamentos de 2020 e de 2022, as linhas do SIGEF que faltavam (604 e 910) acham o contrato
pela unidade gestora do empenho original, e o resultado chega a 100%. O percentual do SICOP é
sem a regra da outra unidade.

No arquivo de pagamentos de 1º a 24/12/2026, o pago é a soma de "Líquido", "Retenção" e
"Estorno", que vem negativo. No contrato 2026CT008360, essa soma é igual ao "Valor Pago" da
ficha oficial (R$ 583.999,96).

### Pagamentos comparados com as fichas oficiais

Foram 424 contratos do SIGEF assinados desde 2016, com a ficha já lida. Em todos, o pago pela unidade
gestora do documento é igual ao da ficha, no centavo: R$ 5.300.670.208,63. Em 5 deles há mais
R$ 1.989.587,44 pagos por outra unidade, com a unidade do contrato no empenho original. A ficha oficial
não soma essa parte. A comparação não teve obras do SICOP.

Depois foram lidas as fichas de 10 obras do SICOP, 5 delas com pagamento por outra unidade. O pago é igual ao
da ficha nas 10, no total e em cada ano. Nas obras, a ficha oficial soma também o que outra unidade pagou.

### Pagamentos ligados aos contratos

São 132 meses, de janeiro de 2016 a 24/12/2026: 10.307.916 linhas, das quais 2.601.744 têm número de
contrato.

| Regra | SIGEF, linhas | SIGEF, R$ mi | SICOP, linhas | SICOP, R$ mi |
|---|---|---|---|---|
| Mesma unidade no documento e no empenho original (R13.2) | 2.295.326 | 25.306,8 | 273.672 | 12.720,7 |
| Unidades diferentes, só a do documento tem o contrato (R13.3) | 0 | 0 | 10 | 0,3 |
| Unidades diferentes, só a do empenho original tem (R13.3) | 5.185 | 34,3 | 0 | 0 |
| As duas têm: decidido pelo credor (R13.3) | 0 | 0 | 0 | 0 |
| As duas têm: em dúvida (R13.3) | 0 | 0 | 0 | 0 |
| Obra em outra unidade (R14) | — | — | 20.772 | 1.233,4 |
| Sem ligação: número fora da base | 0 | 0 | 6.252 | 407,5 |
| Sem ligação: obra em mais de uma unidade | — | — | 98 | 12,7 |
| Sem ligação: obra com outro credor | — | — | 429 | 6,1 |

Cobertura das obras nos pagamentos, por ano:

| Ano | Valor (R$ mi) | Sem a R14, em linhas | Em valor | Com a R14, em linhas | Em valor |
|---|---|---|---|---|---|
| 2016 | 1.115,9 | 69,1% | 71,3% | 99,0% | 98,8% |
| 2017 | 1.224,3 | 83,3% | 78,1% | 98,2% | 99,1% |
| 2018 | 909,0 | 82,2% | 67,8% | 98,0% | 96,0% |
| 2019 | 436,5 | 71,8% | 58,9% | 98,4% | 98,5% |
| 2020 | 440,2 | 70,7% | 84,7% | 99,3% | 98,5% |
| 2021 | 528,6 | 93,5% | 91,8% | 99,4% | 95,5% |
| 2022 | 1.641,5 | 96,4% | 94,0% | 98,5% | 96,3% |
| 2023 | 1.085,7 | 97,5% | 96,3% | 99,5% | 99,0% |
| 2024 | 1.958,2 | 98,5% | 99,1% | 100% | 100% |
| 2025 | 2.660,5 | 98,7% | 98,9% | 99,9% | 99,7% |
| 2026, até 24/12 | 2.380,3 | 91,2% | 87,3% | 92,1% | 89,5% |

### Carga dos empenhos

São 132 meses, de janeiro de 2016 a 26/12/2026: 1.929.308 linhas, das quais 445.881 têm número de contrato.
Todas as do SIGEF foram ligadas ao contrato. As linhas, as linhas com contrato e o valor com contrato de cada
ano são iguais aos medidos no download, nos empenhos e nos pagamentos.

### Empenhos comparados com as fichas oficiais

Foram 160 contratos do SIGEF assinados desde 2021, encerrados e com fim até 31/08/2026, com a
ficha lida em 28/12/2026.

- A escolha não foi por sorteio: são fichas lidas em conferências anteriores do site.
- Nas 160 fichas, o empenhado é igual ao pago.
- A soma dos arquivos anuais de empenho é igual à ficha em 42 contratos, maior em 118 e menor em
  nenhum. No conjunto, são R$ 2.250,6 milhões nos arquivos e R$ 2.140,3 milhões nas fichas.
- No contrato 2021CT000724, da unidade gestora 450001, o arquivo de 2021 traz R$ 14,60 milhões,
  e os seguintes não têm nenhuma linha. A ficha traz R$ 12,86 milhões.

A diferença é compatível com a fonte: o arquivo registra o que foi empenhado em cada ano, e não traz o
cancelamento posterior de restos a pagar. É por isso que o site não soma os anos.

## Requirements (EARS)

### Coleta
- R1: THE SYSTEM SHALL fazer a primeira carga com arquivos já baixados e validados, listados em um
  manifesto (R7). A carga lê os arquivos originais, e não um resumo pronto. O subcomando de
  download do `ingest` fica para a fase 4. Ele roda na máquina de quem opera, e nunca no cluster.
- R2: THE SYSTEM SHALL usar o Portal da Transparência como fonte dos empenhos e dos pagamentos. Os
  Dados Abertos ficam só para conferência.
- R3: THE SYSTEM SHALL fazer um pedido por vez, um mês por arquivo no portal, com pausa de
  pelo menos 5 segundos.
- R4: WHEN um arquivo já baixado e validado existir, THE SYSTEM SHALL pular o download, para
  poder parar e continuar depois.
- R5: IF o servidor demorar mais de 10 minutos ou responder 5xx, THEN THE SYSTEM SHALL tentar
  de novo até três vezes, com espera crescente, e depois registrar o mês como pendente.
- R6: IF o servidor responder 401, 403, 429 ou 444, ou pedir verificação humana, THEN THE
  SYSTEM SHALL parar tudo e avisar. Nunca contornar.
- R7: THE SYSTEM SHALL guardar endereço, data do download, tamanho e hash de cada arquivo.
  Os arquivos ficam fora do repositório.

### Carga
- R8: THE SYSTEM SHALL gravar só o agregado por mês, unidade gestora do documento, unidade
  gestora do empenho original, contrato, etapa (empenho ou pagamento) e tipo de documento, com
  valor e quantidade. As duas unidades ficam em colunas separadas, porque a R13 usa as duas.
- R9: THE SYSTEM SHALL NOT gravar histórico, observações, nome nem documento do credor. Linhas
  sem contrato são só contadas, por modalidade.
- R10: WHEN um período for carregado de novo, THE SYSTEM SHALL substituir o período inteiro
  em uma única transação.
- R11: IF faltar coluna obrigatória, ou houver data fora do mês, valor ou tipo de documento fora do
  formato conhecido, THEN THE SYSTEM SHALL recusar o arquivo sem alterar nada. Data fora do mês só entra
  com exceção registrada no manifesto, com registro, data e valor iguais aos do arquivo, e dentro do mesmo
  ano. O mês do arquivo é o contábil, e é ele que vale. Linha com número errado
  de colunas só entra com reparo registrado no manifesto e de remontagem única: um só jeito de juntar os
  pedaços, com mudança apenas no texto livre. Sem isso, o arquivo é recusado.
- R12: THE SYSTEM SHALL ler o arquivo em fluxo, com até 256 MiB de memória.

### Modelo
- R13: THE SYSTEM SHALL ligar os documentos ao contrato por unidade gestora e número:
  1. Números de contrato e de empenho se repetem entre unidades e reiniciam a cada ano. A ligação nunca
     é feita só pelo número, salvo a R14.
  2. WHEN a unidade do documento for igual à do empenho original, vale essa unidade e o número.
  3. WHEN as unidades forem diferentes e só uma tiver o contrato, vale essa. Se as duas tiverem, decide a
     raiz do documento do credor, comparada na carga e não gravada. Se ainda houver dúvida, o documento
     fica sem ligação e é contado.
  4. O pago pela unidade do contrato e o pago por outra unidade ficam separados. O total soma os dois.
     Na ficha, quando houver: no SIGEF, "Inclui R$ X pagos por outra unidade gestora, que a ficha oficial
     não soma."; nas obras, só "Inclui R$ X pagos por outra unidade gestora."
  5. Os arquivos não trazem a gestão. Se o mesmo par existir em duas gestões, fica sem ligação e é
     contado.
- R14: WHERE a obra do SICOP não for achada na unidade gestora do documento, THE SYSTEM SHALL
  ligá-la pelo número só quando ele existir em uma única unidade da base e a raiz do documento
  do credor for a do contratado. A comparação é feita na carga, e o documento não é gravado.
  Os outros casos ficam sem ligação e são contados. Depois do download completo, a regra é
  medida também nos pagamentos, por ano, em linhas e em valor, com o registro do que sobra sem
  ligação. IF a cobertura de obras for baixa em algum ano, THEN as obras desse ano só entram no
  resumo do ano (R23) depois de aprovação.
- R15: WHERE uma obra estiver nos dois sistemas, THE SYSTEM SHALL reunir os documentos dos dois
  números.
- R16: THE SYSTEM SHALL calcular o pago como Líquido + Retenção + Estorno, e o empenhado no ano
  como Emissão + Reforço + Anulação + Estorno, com os sinais do arquivo.
- R17: THE SYSTEM SHALL guardar o empenhado sempre com o ano. Nenhuma tabela, resposta da API
  ou CSV traz a soma de anos do empenhado, nem por contrato nem por ano de assinatura.
- R18: THE SYSTEM SHALL guardar, por etapa, os meses carregados. Mês faltante no meio do
  período é erro de teste.
- R19: THE SYSTEM SHALL manter as somas do site como estão hoje. Empenhado e pago nunca são
  somados ao contratado.
- R20: THE SYSTEM SHALL listar, para conferência interna, contrato fora da soma que tenha
  pagamento. A lista não muda nenhum número.

### Telas
- R21: THE SYSTEM SHALL publicar as telas só depois que os pagamentos estiverem carregados.
  Empenhado sozinho não vai ao ar.
- R22: Na ficha, THE SYSTEM SHALL mostrar, nesta ordem, valor na assinatura, valor atual,
  diferença e total pago, e uma
  tabela com gráfico, por ano, de "Empenhado no ano" e "Pago no ano". Só a coluna do pago tem
  total.
- R23: No ano, THE SYSTEM SHALL mostrar "Contratos assinados em AAAA", com o contratado e o pago
  até a data dos dados, sempre dos mesmos contratos. O empenhado fica só na ficha. A página avisa que
  contratos recentes ainda têm pagamentos por vir e não mostra percentual pago. No ano em curso, avisa até
  quando vão as obras (data do `mart_corte`) e que há pagamentos de obras que ainda não estão na base.
  Todas as páginas de ano explicam que aditivos e prorrogações feitos depois também são pagos, e por isso
  o pago pode passar do contratado.
- R24: WHERE o período carregado não cobrir a vida toda do contrato, THE SYSTEM SHALL escrever o
  período coberto ("Pago de MM/AAAA a MM/AAAA") e não mostrar o valor como total. No resumo do
  ano, só entram anos com cobertura completa.
- R25: WHERE o pago for maior que o valor na assinatura ou que o atual, THE SYSTEM SHALL mostrar
  os valores, sem comentário nem destaque. A nota "saldo não usado no encerramento" some quando o
  pago passa do valor atual.
- R26: IF não houver documento, THEN THE SYSTEM SHALL mostrar "Nenhum pagamento encontrado no
  período", sem concluir que nada foi pago.
- R27: THE SYSTEM SHALL aplicar as proteções atuais a contratos com texto omitido e a pessoas
  físicas.
- R28: Na Metodologia, THE SYSTEM SHALL explicar as três etapas da despesa, por que o empenho se
  repete a cada ano, por que os anos do empenhado não são somados e os limites desta spec.
- R29: No CSV de contratos, THE SYSTEM SHALL incluir o valor pago e a data até a qual ele vale, sem
  empenhado. Sem pagamento encontrado, o valor fica vazio. Contrato anterior aos dados fica com os dois vazios.
- R30: WHERE uma obra estiver nos dois sistemas, a ficha do registro que não conta aponta para a obra que
  reúne os pagamentos.
- R31: IF faltar algum mês de empenho de um ano, THEN a ficha não mostra o empenhado desse ano.

## Fases
1. **Prova:** feita. Resultado acima.
2. **Download completo:** pagamentos de 2016 em diante e empenhos de 2016 em diante,
   com manifesto. Medir a R14 nos pagamentos.
3. **Carga, modelo, API e telas**, com staging e conferência. A comparação do pago com as fichas
   oficiais é ponto de parada: API e telas só começam depois de aprovação. O empenhado e o pago
   vão ao ar juntos.
4. **Atualização:** criar o subcomando de download. A cada rodada, recarregar o ano corrente inteiro e, em
   janeiro e fevereiro, também o ano anterior, porque a fonte corrige a ligação com contratos meses depois.
   Depois de cada carga nova de contratos, recarregar os documentos: a comparação do credor usa a base do
   dia. Avaliar o CSV diário de contratos dos Dados Abertos no lugar do download manual, comparando os dois
   na mesma data.

## Casos de borda
- Pagamento de 2026 pode ser de empenho de 2025 (restos a pagar). Conta no ano em que foi pago, e
  por isso o pago de um ano pode ser maior que o empenhado do mesmo ano.
- O mesmo documento de pagamento aparece em várias linhas. O número sozinho não serve para
  eliminar repetição.
- Estorno ou anulação pode deixar o mês negativo. É válido.
- Documento com número nos dois sistemas (207 linhas de pagamento): vale o do SIGEF.
- Dezembro de 2026 foi baixado antes do fim do mês e fica marcado como incompleto.
- A comparação do credor é feita com os contratos da base no dia da carga. Por isso, os documentos são
  carregados de novo depois de cada carga de contratos.

## Limites conhecidos
- **Empenho ligado só à licitação:** pode vir sem o número do contrato e, por isso, não aparece
  na ficha. De 2021 a agosto de 2026, 164.464 linhas (R$ 8.059,4 milhões) têm modalidade de
  licitação e não têm contrato. Não se sabe quantas são de contratos.
- **Cancelamento posterior:** o cancelamento de restos a pagar em ano seguinte não aparece nos
  arquivos anuais de empenho.
- **Obras:** parte dos documentos do SICOP traz um número que não está na base de contratos.
- Empenhado é valor reservado. Não quer dizer entregue nem pago.
- Pagamentos com contrato do SIGEF ou do SICOP foram 11% do valor do arquivo de dezembro de
  2026. O site não pode apresentar esse número como tudo que o Estado pagou nem como tudo que
  uma empresa recebeu.

## Fora do escopo
- Liquidado.
- Folha, diárias, tributos, convênios e emendas.
- Pagamentos a pessoas físicas sem contrato.

## Ver também
- [[021-levantamento-outliers-valor-extremo]] — valor original
- [[051-modelo-dados-site-novo]] — modelo de dados
- [[052-site-por-pergunta]] — site por pergunta
