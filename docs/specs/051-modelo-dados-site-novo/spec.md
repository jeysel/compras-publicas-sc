# Spec 051 — Modelo de dados do site novo

## Tipo
[x] Nova feature  [ ] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Tabelas prontas para o site novo: contratos sem contagem dupla, corte por
sistema de origem, ramo reclassificado e nomes tratados. As telas do site atual
continuam nas marts antigas, sem coluna a menos.

> A [[053-fora-da-soma]] acrescenta sinais à regra dos repetidos, muda o principal do
> recadastro e cria três motivos para ficar fora da soma. A [[055-recadastro-em-dobro]]
> alcança o recadastro com documento mal escrito ou exercício repetido. Valem as regras de lá.

## Contexto
A base junta dois sistemas: o SIGEF (contratos, autorizações e atas) e o SICOP
(obras). A leitura dela mostrou o que distorce uma soma simples:

- a mesma obra aparece nos dois sistemas (252 registros);
- um contrato ganha número novo a cada exercício (399 registros, R$ 1.555,3 mi);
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
- R3: WHEN registros do SIGEF do mesmo órgão e fornecedor tiverem o mesmo número e
  ano de documento legal, um por exercício e assinados a até 15 dias do primeiro,
  THE SYSTEM SHALL contar só o do exercício mais antigo.
  — `unit:int_contratos_recadastro_regra`
- R4: IF um exercício se repetir no grupo, THE SYSTEM SHALL deixar o grupo inteiro
  fora da regra R3. — `unit:int_contratos_recadastro_regra`
- R5: WHEN um contrato constar em `stg_excecao_valor`, THE SYSTEM SHALL tratá-lo
  como valor suspeito, pela chave (unidade gestora, número).
  — `unit:stg_contratos_classifica_registro`
- R6: THE SYSTEM SHALL marcar `fl_conta_no_total` só no que não é ata, inativo,
  repetido, recadastro nem valor suspeito. — `unit:mart_contrato_valores_e_total`

### Valores
- R7: THE SYSTEM SHALL usar `vl_original` nas somas entre anos e deixar o valor da
  ata só em `vl_limite_ata`. — `unit:mart_contrato_valores_e_total`,
  `unit:mart_ano_respeita_o_corte`
- R8: WHERE houver recadastro, THE SYSTEM SHALL medir o aumento do valor original
  do primeiro registro até o valor atual do incluído por último, e deixá-lo nulo se
  os inícios de vigência diferirem mais de 15 dias ou se o último estiver em edição.
  — `unit:int_contratos_recadastro_regra`, `unit:mart_contrato_valores_e_total`
- R9: THE SYSTEM SHALL manter `fl_aditivo_inconsistente` só como informação, sem
  tirar o contrato das medidas de aumento. — `unit:mart_contrato_valores_e_total`

### Corte
- R10: WHEN `ingest upsert` gravar registros de um sistema, THE SYSTEM SHALL
  atualizar a data de carga só desse sistema em `control.pipeline_metadata`.
  — `TestUpsertGravaDataDaCargaPorSistema`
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
| `cod_fornecedor` = raiz do CNPJ ou código da fonte | Só raiz | Fornecedor estrangeiro não tem CNPJ |

### Componentes afetados
- `dbt/models/staging/`: `stg_contratos`, `stg_excecao_valor`.
- `dbt/models/intermediate/`: `int_contratos_repetidos`, `int_contratos_recadastro`,
  `int_contratos_ramo`, `int_orgaos`.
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
- O recadastro é uma aproximação: sem número de documento legal comparável, o
  registro continua contando.
- A amostra do ramo foi rotulada por um agente de IA, sem ver a resposta da regra, e
  ninguém a revisou. As regras foram ajustadas com ela. A primeira medida, antes do ajuste, foi de 84,2% no geral.

## Fora do escopo
- Telas, rotas da API e texto da metodologia do site novo. O texto precisa dizer
  que a regra do recadastro é uma aproximação.
- Remover as marts antigas.

## Ver também
- [[021-levantamento-outliers-valor-extremo]] — origem de `fl_valor_suspeito`
- [[034-fronteira-cobertura-temporal-2016]] — piso de 2016
- [[048-migracao-postgres-para-bigquery]] — adiada
