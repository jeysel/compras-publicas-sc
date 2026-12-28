# Spec 053 — Fora da soma

## Tipo
[x] Nova feature  [x] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [x] em implementação  [ ] implementado  [ ] arquivado

## Resumo
A soma deixa de contar o que não virou contrato e as obras repetidas que a regra de 30
dias não alcançava. Uma aba de Contratos reúne tudo o que não é somado, com o motivo.

## Contexto
A leitura da base de 27/12/2026 mostrou três distorções:

- 2.188 registros "Em edição", com R$ 1.302,0 milhões, entravam na soma.
- 3.450 contratos encerrados ou rescindidos com valor atual de até R$ 1, com R$ 1.073,1
  milhões na assinatura, também.
- 64 registros do SIGEF repetiam obras do SICOP, com R$ 268,5 milhões, assinados a mais de
  30 dias um do outro ou em outra unidade gestora.

## Requirements (EARS)

Cada item termina com o teste que o cobre: `unit:` é teste unitário do dbt, `assert_` é
teste de dados, `int:` é teste em `api/internal/httpapi/integration_test.go`, `web:` é
teste em `web/tests` e `captura:` é conferência visual em 390, 768 e 1280 px, nos dois temas.

### Repetidos entre SIGEF e SICOP
- R1: WHEN raiz do CNPJ e valor original forem iguais, acima de R$ 10 mil, com assinaturas a
  até 365 dias, e o número do documento legal do SIGEF for o da obra no SICOP, THE SYSTEM
  SHALL contar só a do SICOP, mesmo entre unidades gestoras diferentes.
  (`unit:int_contratos_repetidos_outros_sinais`)
- R2: WHEN as mesmas condições valerem na mesma unidade gestora e o valor atual no SIGEF for
  zero, THE SYSTEM SHALL contar só a do SICOP. (`unit:int_contratos_repetidos_outros_sinais`)
- R3: IF só empresa, valor e data distante coincidem, THE SYSTEM SHALL manter os dois na
  soma. (`unit:int_contratos_repetidos_outros_sinais`)
- R4: THE SYSTEM SHALL pôr cada contrato em um par só. (`unit:int_contratos_repetidos_um_para_um`,
  `assert_repetidos_sem_par_restante`)

### O que não virou contrato
- R5: WHEN a situação é "Em edição", THE SYSTEM SHALL marcar `fl_em_edicao`.
  (`unit:stg_contratos_registro_sem_contrato`)
- R6: WHEN a situação é "Encerrado" ou "Rescindido" e o valor atual é de até R$ 1, THE SYSTEM
  SHALL marcar `fl_sem_execucao`. (`unit:stg_contratos_registro_sem_contrato`)
- R7: WHEN resumo e objeto trazem só a palavra "teste", THE SYSTEM SHALL marcar `fl_teste`.
  (`unit:stg_contratos_registro_sem_contrato`)
- R8: THE SYSTEM SHALL não aplicar R5 e R6 a atas: nelas, valor zero é saldo não usado.
  (`unit:stg_contratos_registro_sem_contrato`)
- R9: IF o registro que ficaria no lugar do dobrado não conta na soma, THE SYSTEM SHALL manter
  o outro. (`unit:int_conferencia_registro_acompanha_a_fonte`)

### Um motivo por registro
- R10: THE SYSTEM SHALL dar a cada registro fora da soma um motivo só, na ordem inativo,
  repetido, em dobro, em conferência, teste, em edição, sem execução.
  (`unit:mart_contrato_motivo_e_titulo`)
- R11: THE SYSTEM SHALL ter o total de registros igual à soma de fora da soma, atas,
  assinados depois do corte e contados. (`assert_fora_da_soma_fecha`, int:
  `CadaRegistroEmUmLugar`)
- R12: THE SYSTEM SHALL recalcular as marcas a cada execução do dbt, sem lista manual além de
  `stg_excecao_valor` e `stg_conferencia_registro`.
- R13: WHILE a fonte publica o valor e a situação do dia da conferência, THE SYSTEM SHALL
  manter o contrato de `stg_excecao_valor` fora da soma. WHEN um deles muda, THE SYSTEM
  SHALL aplicar só as regras automáticas e marcar `fl_reconferir`.
  (`unit:stg_contratos_excecao_acompanha_a_fonte`)

### Aba "Fora da soma"
- R14: THE SYSTEM SHALL servir `/contratos?aba=fora-da-soma` com os registros que têm motivo,
  do maior para o menor valor publicado, sem somar nada. (int: `AbaForaDaSoma`)
- R15: THE SYSTEM SHALL filtrar a aba por motivo e mostrar quantos registros há em cada um com
  os outros filtros. O CSV segue os mesmos filtros. (int: `AbaForaDaSoma`)
- R16: THE SYSTEM SHALL levar para a aba, já filtrada, os links das listas, da Metodologia e
  das páginas de órgão e empresa. (web: `fora-da-soma`, captura)
- R17: THE SYSTEM SHALL dizer na aba que estar ali não indica irregularidade. (captura)

### Textos e nomes
- R18: WHEN a fonte publica "¿", THE SYSTEM SHALL trocar por travessão, aspas ou apóstrofo,
  conforme a posição. (`unit:stg_contratos_troca_interrogacao`)
- R19: IF o resumo tem uma palavra só ou só palavras genéricas, THE SYSTEM SHALL usar o objeto
  como título. (`unit:mart_contrato_motivo_e_titulo`)
- R20: WHEN dois órgãos têm o mesmo nome, THE SYSTEM SHALL mostrar os anos de uso de cada
  código e manter os totais separados. (`unit:mart_orgao_periodo_no_nome_repetido`)
- R21: WHEN a mesma raiz de CNPJ aparece com um nome que não parece variação do nome em uso,
  THE SYSTEM SHALL avisar na página da empresa e mostrar o nome da fonte.
  (`unit:mart_fornecedor_outro_nome_sem_palavra_em_comum`, int: `OutroNomeNoMesmoCNPJ`)

## Design
| Decisão | Alternativa considerada | Motivo |
|---------|------------------------|--------|
| Segundo sinal para datas entre 31 e 365 dias | Só empresa e valor iguais | Contratos anuais de mesmo valor com a mesma empresa são comuns |
| `motivo_fora` calculado na mart | Repetir a ordem na API e na Metodologia | Três cópias da ordem já divergiam no caso da ata em conferência |
| Aba ordenada pelo valor publicado, com os em conferência na frente | Em conferência por último, como na lista geral | Nesta aba, o valor a confirmar é o assunto |
| Ata e assinado depois do corte fora da aba | Uma aba com tudo o que não soma | A ata tem filtro de tipo, e o outro entra sozinho na soma na carga seguinte |
| Exceção de valor presa ao que foi conferido | Exceção permanente | A fonte corrige valores, e a correção precisa voltar para a soma |
| Aviso neutro quando o CNPJ tem outro nome | Separar os contratos | Pode ser troca de razão social; o nome não prova qual cadastro está certo |
| Valor alto sozinho não tira da soma | Teto por valor | Os maiores contratos são reais |

## Casos de borda
- Contrato de `stg_excecao_valor` com dois campos errados juntos que muda só de situação →
  nenhuma regra automática o alcança, e ele volta para a soma até a nova conferência. O
  relatório de cada carga lista esses casos.
- Três registros da mesma obra, dois deles no SIGEF → só um forma par; o outro continua na soma.
- Obra do SICOP com situação "Inativado" e número comum → sai como registro inativo.
- Obra do SICOP em edição, sem execução ou de teste → não forma par: conta a do SIGEF.
- Endereço guardado com `motivo=recadastro`, motivo que deixou de existir → abre a aba inteira.
  (int: `MotivoExtinto`)

## Fora do escopo
- Trocar o valor original pelo de assinatura lido na página do contrato.
- Ramo de atividade.

## Referências de código
- `dbt/models/staging/stg_contratos.sql`, `stg_excecao_valor.sql` — marcas de cada registro.
- `dbt/models/intermediate/int_contratos_repetidos.sql`, `int_conferencia_registro.sql`.
- `dbt/models/marts/mart_contrato.sql` — `motivo_fora` e `fl_conta_no_total`.
- `api/internal/site/contratos.go` — aba, filtro e contagem por motivo.
- `web/src/paginas/contratos.ts`, `web/src/partes/contratos.ts`.

## Ver também
- [[021-levantamento-outliers-valor-extremo]] — valores em conferência
- [[051-modelo-dados-site-novo]] — tabelas do site
- [[052-site-por-pergunta]] — páginas e API
