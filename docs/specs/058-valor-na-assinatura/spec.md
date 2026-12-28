# Spec 058 — Valor na assinatura e contratos de vários anos

## Tipo
[x] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [x] em implementação  [ ] implementado  [ ] arquivado

## Resumo
Conferir, pela ficha oficial, o valor na assinatura de contratos em que o original publicado já inclui
alterações, e mostrar contratos de vários anos de um jeito que dê para comparar.

## Contexto
O valor original de um contrato nunca muda. Aditivo, reajuste e prorrogação mudam só o valor atualizado.
A fonte nem sempre segue essa regra: quando um cadastro é refeito, o campo "valor original" passa a trazer
o valor daquele dia, com as alterações já feitas, e o fim original pode trazer a data prorrogada. O site
diz apenas que o Portal da Transparência publica assim.

Exemplo, 2021CT000206 (contrato 166/2020):

| | |
|---|---:|
| Original publicado | 45.580.756,01 |
| Valor atualizado | 42.276.352,78 |
| Soma de todas as alterações | 35.436.352,78 |
| Atualizado menos alterações | **6.840.000,00** |
| Original publicado menos as alterações positivas (38.740.756,01) | **6.840.000,00** |
| Valor no contrato assinado, por 12 meses | **6.840.000,00** |

Além disso, um contrato assinado por 5 anos conta inteiro no ano da assinatura. O total assinado está
certo, mas não serve para comparar contratos com prazos diferentes.

## Requirements (EARS)

### Leitura das fichas
- R1: THE SYSTEM SHALL ler fichas do SIGEF de contratos que entram na soma, com original de R$ 1 milhão ou
  mais, que tenham um destes sinais: prazo publicado acima de 18 meses; inclusão mais de um ano depois da
  assinatura; original diferente do arquivo de março de 2026. O sinal só escolhe o que ler e nunca
  autoriza trocar um valor.
- R2: THE SYSTEM SHALL fazer um pedido por vez, com pelo menos 2 segundos de pausa, e parar tudo se a fonte
  recusar o acesso ou pedir verificação humana. A leitura recomeça de onde parou. Só ficam valores, datas,
  situação, a lista de alterações e o endereço do documento; nome e CPF são descartados em memória.

### Valor na assinatura
- R3: THE SYSTEM SHALL calcular `valor na assinatura = atualizado − todas as alterações` e aceitar o
  resultado só quando ele for maior que zero e o original publicado for igual, no centavo, a:
  1. o próprio valor calculado: o original está certo e nada muda;
  2. o calculado mais todas as alterações, aumentos e reduções, até a data de inclusão;
  3. o calculado mais todas as alterações positivas.

  Nenhuma outra data é tentada. É a mesma conta da R30 da spec 057.
- R4: WHERE uma alteração puder ser parcela já prevista na assinatura, THE SYSTEM SHALL decidir pelo valor
  total e pela vigência do contrato assinado, quando o documento estiver no portal. Sem documento, só
  corrige se a ficha descrever prorrogação ou renovação. Na dúvida, não troca.
- R5: Há essa dúvida quando a vigência passa de 13 meses e o que foi acrescentado em uma data fica entre 80%
  e 125% do calculado, ou se repete de um ano para outro com valor próximo.
- R6: IF as contas não fecharem, ou o calculado passar do original de março de 2026, THEN THE SYSTEM SHALL
  manter o valor publicado, avisar na ficha do contrato e registrar o motivo. O valor de março serve só de
  teste.
- R7: THE SYSTEM SHALL confirmar o prazo na assinatura pelo documento, ou pelo fim publicado quando nenhuma
  alteração de prazo tiver sido feita até a data de inclusão. Fora disso, o prazo fica "não confirmado". Doze
  meses nunca são supostos.

### Correção que não se desfaz
- R8: WHEN a fonte mudar o original, o atualizado, a situação ou a data de assinatura de um contrato
  corrigido, THE SYSTEM SHALL manter a correção e pôr o contrato na lista "reconferir"
  (`int_reconferir`). É a R32 da spec 057.
- R9: IF só o atualizado mudar, THEN THE SYSTEM SHALL manter o valor na assinatura e mostrar o atualizado
  novo. Em `assinatura_sem_final`, continua sem mostrar diferença.
- R10: Mudança do ano de assinatura aparece à parte na lista.
- R11: As regras de saldo e de valor final usam o valor na assinatura corrigido.

### Equivalente a 12 meses
- R12: THE SYSTEM SHALL calcular no dbt, para contratos de bens e serviços com prazo na assinatura acima de
  13 meses, `valor na assinatura ÷ meses × 12`, com meses = dias ÷ 30,4375.
- R13: Prazo de até 13 meses, contrato que conta pelo valor final ou empenhado e prazo não confirmado ficam
  com o próprio valor. O último é contado em "prazo não confirmado", e a ficha dele não mostra a medida.
- R14: Obras e atas não entram, nem o que está no ramo "Obras e construção" registrado no SIGEF.
- R15: THE SYSTEM SHALL dizer que é uma conta do site, e não dado oficial, valor gasto ou previsão para um ano.

### Telas
- R16: "Valor atual" passa a ser "Valor atualizado", o nome da fonte. Campos da API e colunas do CSV não
  mudam de nome; os novos entram no fim.
- R17: A ficha do contrato corrigido, com a conta fechada, mostra a conta logo abaixo dos números grandes. O
  original publicado aparece só na frase que explica a conta.
- R18: Empresa e órgão mostram o pago por ano, só dos contratos que entram na soma da página, com o ano em
  curso marcado como incompleto. O empenhado não é somado entre anos.
- R19: As abas de aumentos e reduções dizem, antes da lista, que a diferença reúne prorrogações, reajustes e
  acréscimos e não indica irregularidade.
- R20: Cadastros de teste saem dos contratos recentes, e continuam na busca e em "Fora da soma".

### Não-funcionais
- R21: `dbt run` termina em até 600 segundos com os limites do Job.
- R22: A API publicada antes desta entrega continua funcionando com as tabelas novas: nenhuma coluna é
  apagada nem renomeada.

## Design

### Decisões de arquitetura
| Decisão | Alternativa considerada | Motivo |
|---|---|---|
| Modelo `stg_ficha_assinatura` gerado por `ingest gerar-assinatura` | seed, ou linhas à mão em `stg_conferencia_registro` | são centenas de linhas; `dbt seed` nunca roda em base real; o arquivo versionado traz fonte e data em cada linha |
| `stg_conferencia_registro` continua, e prevalece | migrar as conferências antigas | nenhuma conferência já aceita muda |
| A conta usa centavos inteiros | número com vírgula flutuante | a igualdade é no centavo |
| Equivalente e pago por ano prontos no dbt | calcular na API | uma só regra e consultas curtas |
| Conta do contrato em tabela própria (`mart_contrato_assinatura`) | mais colunas em `mart_contrato` | só alguns contratos têm a conta |

### Resultado
Fichas lidas em 28/12/2026, somadas às que já estavam guardadas de conferências anteriores:

| Resultado | Contratos |
|---|---:|
| Corrigido | 584 |
| Original certo | 557 |
| Já corrigido antes, com o mesmo valor | 15 |
| Não trocado: alteração pode ser parcela já prevista | 59 |
| Não trocado: o original publicado não é explicado pelas alterações | 54 |
| Não trocado: o contrato assinado traz outro valor | 23 |
| Não trocado: calculado maior que o original anterior | 8 |
| Não trocado: atualizado não combina com as alterações | 1 |

O número de contratos na soma não mudou em nenhum ano. O valor mudou assim, na mesma carga:

| Ano | Contratos | Antes | Depois | Bens e serviços: assinado | Equivalente a 12 meses | Prazo não confirmado |
|---|---:|---:|---:|---:|---:|---:|
| 2016 | 6983 | 2.243.644.756,85 | 2.220.830.924,93 | 1.369.114.567,91 | 1.313.550.718,64 | 11 |
| 2017 | 7577 | 1.539.053.936,38 | 1.469.253.835,54 | 1.009.065.080,60 | 975.138.286,13 | 14 |
| 2018 | 6603 | 2.103.437.175,16 | 1.915.682.341,91 | 1.565.466.407,21 | 1.518.421.340,09 | 43 |
| 2019 | 4985 | 1.734.517.114,07 | 1.564.502.802,84 | 1.168.350.302,51 | 1.105.623.842,50 | 42 |
| 2020 | 4436 | 2.346.615.797,23 | 2.027.248.348,69 | 1.516.428.281,44 | 1.396.496.364,04 | 61 |
| 2021 | 4387 | 4.797.710.154,66 | 4.166.856.680,67 | 2.478.401.509,19 | 2.232.019.760,25 | 41 |
| 2022 | 5402 | 8.173.862.431,50 | 7.706.911.094,20 | 3.018.503.838,37 | 2.864.498.629,10 | 76 |
| 2023 | 3798 | 4.585.081.359,03 | 3.989.592.188,23 | 3.046.438.559,41 | 2.734.740.926,76 | 59 |
| 2024 | 3689 | 4.131.939.871,44 | 4.043.228.485,56 | 2.006.155.848,70 | 1.369.304.511,16 | 27 |
| 2025 | 5367 | 3.929.209.797,26 | 3.882.282.964,03 | 2.571.200.401,80 | 1.758.284.200,23 | 14 |
| 2026 | 4433 | 4.789.521.215,81 | 4.789.333.823,96 | 2.803.686.072,32 | 1.900.016.211,35 | 2 |
| **Total** | **57.660** | **40.374.593.609,39** | **37.775.723.490,56** | | | |

O ano de 2026 vai até o corte da base. O assinado e o equivalente não incluem obras.

Do documento, o que cada leitura decidiu:

| O contrato assinado mostra | O que o site faz |
|---|---|
| O valor calculado, ou vigência de até 13 meses sem outro total | Corrige |
| O total de vários anos, diferente do calculado | Usa o total do documento e não mostra diferença |
| Vigência de vários anos, sem total legível | A descrição da ficha decide o valor; o prazo é o do documento |
| Outro valor para o mesmo período | Não troca |
| Um contrato anterior ao número lido, um anúncio ou texto ilegível | Vale como sem documento |

### Componentes afetados
- `ingest/internal/fichas`, `ingest/internal/portal`, `ingest/cmd/ingest` — `ler-fichas` e `gerar-assinatura`.
- `dbt/models/staging/stg_ficha_assinatura.sql` — o que a ficha mostrou, por contrato.
- `dbt/models/intermediate/int_conferencia_registro.sql`, `int_reconferir.sql` — correção que persiste.
- `dbt/macros/prazo.sql` — meses e equivalente a 12 meses.
- `dbt/models/marts/mart_contrato_assinatura.sql`, `mart_ano_equivalente.sql`,
  `mart_fornecedor_pagamento_ano.sql`, `mart_orgao_pagamento_ano.sql`.
- `api/`, `web/` — telas.

## Casos de borda
- O documento mostra que o valor já era de vários anos → vale o do documento, com a referência guardada. O
  atualizado desses contratos só soma os anos já lançados na fonte, e por isso a diferença não aparece
  (`assinatura_sem_final`). O valor pode ficar maior que o original publicado.
- Uma conferência anterior de outro tipo (final, empenhado, original) dá valor diferente do da ficha → vale a
  anterior. São 11 contratos, listados para revisão.
- Alterações com soma negativa → a conta aparece como "Mais as reduções feitas depois da assinatura".
- A ficha e a base trazem valores diferentes → não troca; o contrato vai para a lista.
- Contrato que passou o saldo para outro número → continua contando pelo valor final, e a ficha mostra o valor
  na assinatura corrigido.

## Fora do escopo
- Atualização mensal em um comando ([[057-atualizacao-mensal]]).
- Contratos abaixo de R$ 1 milhão ou sem os sinais da R1: podem ter o mesmo problema, e a Metodologia diz isso.
- Contratos assinados antes de 2016.

## Ver também
- [[051-modelo-dados-site-novo]] — valor que conta e conferências anteriores.
- [[055-empenhado-e-pago-por-contrato]] — origem do pago por ano.
- [[057-atualizacao-mensal]] — a mesma regra do valor original, na carga mensal.
