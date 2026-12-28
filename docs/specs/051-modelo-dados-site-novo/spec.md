# Spec 051 — Modelo de dados do site novo

## Tipo
[x] Nova feature  [ ] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Tabelas prontas para o site novo: contratos sem contagem dupla, corte por
sistema de origem, ramo reclassificado e nomes tratados. As telas do site atual
continuam nas marts antigas, sem coluna a menos.

> A [[053-fora-da-soma]] acrescenta sinais à regra dos repetidos e cria três motivos para
> ficar fora da soma. Valem as regras de lá.
>
> Em 28/12/2026, R3, R4, R7 e R8 foram trocadas e entraram R23 a R26. A regra anterior
> tirava da soma os registros que repetiam o documento de um contrato mais antigo. A leitura
> das fichas oficiais mostrou que quase todos são renovações, com empenhos próprios: é
> dinheiro novo. O que se repete é o saldo do registro encerrado.

## Contexto
A base junta dois sistemas: o SIGEF (contratos, autorizações e atas) e o SICOP
(obras). A leitura dela mostrou o que distorce uma soma simples:

- a mesma obra aparece nos dois sistemas (252 registros);
- um contrato ganha número novo a cada renovação, e o saldo do registro encerrado
  reaparece no seguinte;
- ata de registro de preços é limite de compra, não gasto (18.800 registros);
- o ano corrente é comparado com o ano anterior inteiro, e cada sistema chega
  até um dia diferente;
- 33,7% dos contratos caíam no ramo "Outros".

## Requirements (EARS)

Cada item termina com o teste que o cobre. `unit:` é teste unitário do dbt.

### Classificação do registro
- R1: THE SYSTEM SHALL gravar em `stg_contratos` o sistema de origem, o tipo de
  instrumento, a marca de inativo e a raiz do CNPJ.
  — `unit:stg_contratos_classifica_registro`
- R2: WHEN um registro do SIGEF tiver o mesmo órgão, fornecedor e valor original
  (acima de R$ 10 mil) de um do SICOP, com assinaturas a até 30 dias, THE SYSTEM
  SHALL contar só o do SICOP, em pares de um para um pela data mais próxima.
  — `unit:int_contratos_repetidos_um_para_um`, `assert_repetidos_sem_par_restante`
- R3: THE SYSTEM SHALL reunir em `cod_grupo` os registros do SIGEF da mesma unidade
  gestora, gestão, raiz do CNPJ e número de documento legal, sem anos de documento
  diferentes, com o mesmo edital ou outro sinal (mesma assinatura, mesmo original ou
  mesmo começo de objeto). Documento só com o ano não identifica contrato.
  — `unit:int_contratos_grupo_regra`, `assert_grupo_de_uma_unidade_so`
- R4: IF a mesma unidade gestora e o mesmo número aparecerem com duas gestões, THE
  SYSTEM SHALL falhar no teste. — `assert_contrato_uma_gestao_por_numero`
- R5: WHEN um contrato constar em `stg_excecao_valor`, THE SYSTEM SHALL tratá-lo
  como valor suspeito, pela chave (unidade gestora, número).
  — `unit:stg_contratos_classifica_registro`
- R6: THE SYSTEM SHALL marcar `fl_conta_no_total` só no que não é ata, inativo,
  repetido, em dobro nem valor em conferência. — `unit:mart_contrato_valores_e_total`

### Valores
- R7: THE SYSTEM SHALL somar `vl_conta`, que é o `vl_original` salvo em R8, R23,
  R28 e R29, e deixar o valor da ata só em `vl_limite_ata`.
  — `unit:mart_contrato_valores_e_total`, `unit:mart_ano_respeita_o_corte`
- R8: WHEN um registro encerrado terminar abaixo do original e o saldo aparecer em
  outro registro do grupo, THE SYSTEM SHALL contar o valor final. O saldo aparece
  quando: (a) os originais dos exercícios seguintes somam ao menos metade dos saldos
  dos encerrados daquele exercício; (b) um número maior do mesmo exercício tem
  original entre 80% e 125% do saldo; ou (c) um número maior do mesmo exercício tem o
  mesmo original e não foi encerrado abaixo de 90% dele. Em (b) e (c), cada sucessor
  serve a um encerrado só. — `unit:int_contratos_valor_teste_do_saldo`,
  `assert_saldo_sem_sucessor_livre`
- R23: WHILE a fonte publicar o original, o atual e a situação do dia da conferência,
  THE SYSTEM SHALL aplicar `stg_conferencia_registro`: aberto que continuou em outro
  número conta pelo empenhado; registro em dobro sai com o motivo `em_dobro` e a
  ligação para o que conta. WHEN um deles mudar, THE SYSTEM SHALL voltar às regras
  automáticas e marcar `fl_reconferir`.
  — `unit:int_conferencia_registro_acompanha_a_fonte`
- R28: WHERE a ficha oficial mostrar alterações já somadas no original publicado e as
  duas contas da exceção da spec 021 fecharem no centavo, THE SYSTEM SHALL usar o valor
  na assinatura conferido no lugar do original na soma, no saldo (R8) e na diferença
  (R24), sem alterar `vl_original`. Se o saldo seguiu adiante, vale o valor final.
  — `unit:int_contratos_valor_teste_do_saldo`, `unit:mart_contrato_valores_e_total`,
  int: `ValorNaAssinatura`
- R29: WHERE a conferência de um valor em conferência mostrar que só o original ou só o
  final publicado serve, THE SYSTEM SHALL contar o que serve (tipos `original`,
  `original_sem_final` e `final` de `stg_conferencia_registro`) e tirar o registro da
  conferência, nas condições de R23. IF o outro valor não serve, THE SYSTEM SHALL deixar
  a diferença (R24) nula. O tipo `assinatura_sem_final` faz o mesmo quando o valor na
  assinatura está provado (R28) e o atual não serve. — `unit:int_contratos_valor_teste_do_saldo`,
  `unit:mart_contrato_valores_e_total`, int: `ConferidoVoltaParaASoma`
- R30: WHEN um registro em conferência estiver encerrado com original mais de 100 vezes
  maior que o final, e de até R$ 100 milhões, THE SYSTEM SHALL levá-lo ao grupo (R3) e
  ao teste do saldo (R8). Se o saldo seguiu para outro número, ele conta pelo final e
  sai da conferência. O pago não entra na regra.
  — `unit:int_contratos_grupo_regra`, `unit:mart_contrato_valores_e_total`
- R31: WHERE o registro estiver em edição, ou encerrado ou rescindido com o valor atual em
  zero, THE SYSTEM SHALL usar esse motivo, e não o de valor em conferência.
  — `unit:mart_contrato_valores_e_total`
- R24: THE SYSTEM SHALL medir aumento e redução entre o original e o atual do mesmo
  registro e deixá-los nulos em quem passou o saldo adiante.
  — `unit:mart_contrato_valores_e_total`
- R25: IF o aumento vem quase todo de uma alteração só, com pagamento muito abaixo do
  valor atual, THE SYSTEM SHALL mantê-lo na lista e não usá-lo como destaque.
  — `unit:mart_home_destaque_de_aumento`
- R26: THE SYSTEM SHALL contar todo registro no ano da assinatura que a fonte informa,
  também a renovação e o aditivo com número próprio: o contrato passa a valer na
  assinatura. — `unit:mart_contrato_valores_e_total`
- R9: THE SYSTEM SHALL manter `fl_aditivo_inconsistente` só como informação, sem
  tirar o contrato das medidas de aumento. — `unit:mart_contrato_valores_e_total`

### Corte
- R10: WHEN `ingest upsert` gravar registros de um sistema, THE SYSTEM SHALL
  atualizar a data de carga só desse sistema em `control.pipeline_metadata`.
  — `TestUpsertGravaDataDaCargaPorSistema`
- R27: IF o arquivo não trouxer registros de um dos sistemas, THE SYSTEM SHALL avisar
  antes da confirmação, com a data da última carga dele.
  — `TestUpsertAvisaSistemaAusente`, `TestPreviewAvisaSistemaAusente`
- R11: THE SYSTEM SHALL usar como corte a menor das duas datas e parar nela as
  somas do ano corrente e do mesmo período dos outros anos.
  — `unit:mart_ano_respeita_o_corte`
- R12: THE SYSTEM SHALL manter em `mart_contrato` o contrato assinado depois do
  corte, com `fl_depois_do_corte`. — `not_null` da coluna e
  `unit:mart_ano_respeita_o_corte`

### Texto, órgão e ramo
- R13: THE SYSTEM SHALL corrigir o acento quebrado na fonte sem alterar o til
  correto. — `unit:stg_contratos_corrige_acentos`
- R14: THE SYSTEM SHALL remover identificador pessoal de campos de texto, inclusive
  incompleto ou mascarado. — `unit:stg_contratos_limpa_identificador_pessoal`,
  `assert_marts_sem_identificador_pessoal`
- R20: WHEN o contrato trata de uma pessoa determinada (paciente, pessoa acolhida,
  parte em ação de saúde, funeral de pessoa presa), THE SYSTEM SHALL marcar
  `fl_texto_omitido`, trocar resumo e objeto inteiros por um texto fixo e deixar o
  local vazio; na dúvida, o texto sai. O ramo continua vindo do texto original, que
  não passa do staging. — `unit:stg_contratos_omite_texto_de_pessoa_atendida`,
  `assert_marts_sem_pessoa_determinada`
- R21: THE SYSTEM SHALL trocar por `[removido]` o número de processo judicial dos
  demais contratos. — `unit:stg_contratos_omite_texto_de_pessoa_atendida`,
  `assert_marts_sem_pessoa_determinada`
- R22: THE SYSTEM SHALL remover de resumo, objeto, local e busca o nome do contratado
  pessoa física, sem diferenciar acento, maiúscula ou espaço.
  — `unit:stg_contratos_remove_nome_de_pessoa_fisica`,
  `assert_marts_sem_nome_de_pessoa_fisica`
- R15: THE SYSTEM SHALL ter um nome, uma sigla e um `slug_orgao` único por unidade
  gestora. — `unit:int_orgaos_nome_e_sigla`, `unique` de `slug_orgao`
- R16: THE SYSTEM SHALL classificar o ramo pelo resumo e, só se ele não bastar, pelo
  objeto, com acerto de 90% em cada ramo de TI e de 80% no geral.
  — `assert_ramo_amostra_rotulada`

### Tabelas
- R17: THE SYSTEM SHALL dar a mesma soma direto de `mart_contrato`, por ano, por
  órgão e por faixa de valor. — `assert_site_novo_somas_batem`
- R18: THE SYSTEM SHALL deixar pessoa física fora das tabelas de fornecedor.
  — `unit:mart_contrato_valores_e_total` (`cod_fornecedor` nulo)
- R19: WHEN o contrato em destaque na página inicial mudar, THE SYSTEM SHALL deixar
  de mostrar a conferência do anterior. — junção pela chave em `mart_home`,
  revisada à mão; `unique` de (`tipo`, `chave`) em `mart_conferencia`

### Não-funcionais
- THE SYSTEM SHALL manter todas as colunas que a API atual lê.
- THE SYSTEM SHALL responder à página inicial e à busca por trecho em até 50 ms no
  banco (medido em cópia da base: 0,06 ms e 1 ms).

## Design
### Decisões de arquitetura
| Decisão | Alternativa considerada | Motivo |
|---------|------------------------|--------|
| Exceções de valor em modelo com `VALUES` | Seed | `dbt seed` nunca roda em base real |
| Pares em 4 rodadas de "melhor opção mútua" | Laço em PL/pgSQL | Fica em SQL, dá o mesmo resultado do laço (250 pares) e um teste avisa se faltar rodada |
| Data de carga gravada pelo `ingest` | Assinatura mais recente | Uma carga sem contrato novo também conta como carga |
| Índice de trigramas só onde `pg_trgm` existe | Criar a extensão | O banco do CI não a tem, e modelo não cria extensão |
| Classificador novo ao lado do antigo | Trocar o antigo | O site atual não muda até o novo entrar |
| Omitir o texto inteiro do contrato de uma pessoa atendida | Apagar só nome e processo | O resto do texto (doença, idade, cidade) ainda identifica |
| Encerrado conta pelo final só se o saldo reaparece | Pelo final sempre que há registro posterior | Um registro pequeno assinado depois não recebe um saldo grande; o original some da soma sem motivo |
| Valor na assinatura só em contrato lido na ficha | Estimar pela diferença entre original, aditado e atual | A base não diz quais alterações já estão no original; na ficha, a conta fecha no centavo |
| Valor em conferência entra no teste do saldo só se encerrado e de porte comum | Levar todos ao grupo | Um original errado, de bilhões, mudaria a conta dos outros registros do grupo |
| Ano da assinatura também na renovação | Exercício do número | Regra de negócio: o contrato passa a valer na assinatura |
| `int_conferencia_registro` como tabela, sem laço aninhado | View | A leitura repetida da base levava 7 minutos no `dbt run` |
| `cod_fornecedor` = raiz do CNPJ ou código da fonte | Só raiz | Fornecedor estrangeiro não tem CNPJ |

### Componentes afetados
- `dbt/models/staging/`: `stg_contratos`, `stg_excecao_valor`,
  `stg_conferencia_registro`.
- `dbt/models/intermediate/`: `int_contratos_repetidos`, `int_contratos_grupo`,
  `int_conferencia_registro`, `int_contratos_valor`, `int_contratos_ramo`, `int_orgaos`.
- `dbt/models/marts/`: `mart_corte`, `mart_contrato`, `mart_ano`, `mart_orgao`,
  `mart_orgao_ano`, `mart_fornecedor`, `mart_fornecedor_ano`, `mart_home`,
  `mart_conferencia`.
- `ingest/internal/sink/postgres.go`: data de carga por sistema.

## Casos de borda
- Base sem registro de carga (CI, ambiente local) → o corte sai da assinatura mais
  recente de cada sistema.
- Dois órgãos com o mesmo nome → todos os que repetem levam o código no `slug`.
- Fornecedor só com contratos fora das somas → tem página, com total zero.

## Limites conhecidos
- `fl_texto_omitido` vem de expressões sobre o texto. Um jeito novo de citar alguém
  pode escapar, e o teste das marts só conhece os sinais já vistos.
- Num contrato com pessoa física, o nome de outra pessoa citada no texto (cônjuge,
  coproprietário) continua lá.
- O grupo é uma aproximação: sem documento ou edital comparável, o registro fica
  sozinho e o saldo dele pode ser contado duas vezes.
- Só foram lidas fichas de contratos do SIGEF de R$ 50 milhões ou mais. Nos menores, o
  original publicado também pode já incluir alterações.
- Renovação que repete a data de assinatura original conta no ano dessa assinatura.
- A amostra do ramo foi rotulada por um agente de IA, sem ver a resposta da regra, e
  ninguém a revisou. As regras foram ajustadas com ela. A primeira medida, antes do ajuste, foi de 84,2% no geral.

## Fora do escopo
- Telas, rotas da API e texto da metodologia do site novo. O texto precisa dizer
  que o grupo de renovações é uma aproximação.
- Remover as marts antigas.

## Ver também
- [[021-levantamento-outliers-valor-extremo]] — origem de `fl_valor_suspeito`
- [[034-fronteira-cobertura-temporal-2016]] — piso de 2016
- [[048-migracao-postgres-para-bigquery]] — adiada
