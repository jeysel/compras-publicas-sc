# Spec 055 — Recadastro em dobro

## Tipo
[ ] Nova feature  [ ] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [x] em implementação  [ ] implementado  [ ] arquivado

## Resumo
A soma deixa de contar mais de uma vez o contrato recadastrado com o número do documento
mal escrito ou com dois registros no mesmo exercício, e as obras que o SICOP inativou.

## Contexto
A regra da [[051-modelo-dados-site-novo]] junta os registros pelo número e pelo ano do
documento legal, e desiste do grupo inteiro quando há dois no mesmo exercício. Na carga de
27/12/2026, isso deixava na soma:

- 184 registros de contratos já contados, com R$ 616,0 milhões, sendo R$ 470,4 milhões
  assinados em 2023. Exemplo: um contrato de merenda aparece em 2023, 2025 e 2026, e o
  primeiro traz o documento como "00003712023" em vez de "0371/2023".
- 19 obras com situação "Inativado" e número comum, com R$ 28,5 milhões.

Dois registros com o mesmo documento também podem ser lotes ou a divisão do contrato por
unidade. A diferença está na ordem: no recadastro, um cadastro encerra e o outro continua.

## Requirements (EARS)

`unit:` é teste unitário do dbt e `assert_` é teste de dados.

- R1: WHEN o documento legal traz só algarismos que terminam no ano da assinatura, THE SYSTEM
  SHALL ler o número e o ano separados. (`unit:int_contratos_recadastro_em_sequencia`)
- R2: WHEN o ano do documento não se lê, THE SYSTEM SHALL comparar só o número.
  (`unit:int_contratos_recadastro_em_sequencia`)
- R3: WHEN órgão, empresa e número são iguais, as assinaturas estão a até 15 dias e o objeto é
  o mesmo, ou valor e processo são os mesmos, THE SYSTEM SHALL tratar os registros como
  possível recadastro. (`unit:int_contratos_recadastro_em_sequencia`)
- R4: IF os registros são de exercícios diferentes, THE SYSTEM SHALL ligar só quando o anterior
  está encerrado, rescindido ou vencido, ou quando o seguinte começa no fim dele.
  (`unit:int_contratos_recadastro_em_sequencia`)
- R5: IF são do mesmo exercício, THE SYSTEM SHALL ligar só quando o anterior encerrou com até
  75% do valor, o seguinte foi incluído 30 dias ou mais depois e o valor de um fica entre a
  metade e o dobro do outro. (`unit:int_contratos_recadastro_em_sequencia`)
- R6: IF um par do grupo não cumpre R4 ou R5, THE SYSTEM SHALL não ligar nenhum registro dele.
  (`unit:int_contratos_recadastro_em_sequencia`)
- R7: THE SYSTEM SHALL não usar o texto omitido como prova de mesmo objeto.
  (`unit:int_contratos_recadastro_em_sequencia`)
- R8: THE SYSTEM SHALL manter os grupos que a regra da 051 já formava.
  (`unit:int_contratos_recadastro_regra`, `unit:int_contratos_recadastro_principal_valido`)
- R9: WHEN a situação na fonte é "Inativado", THE SYSTEM SHALL marcar `fl_inativo`, com o
  motivo "Registro inativo". (`unit:stg_contratos_classifica_registro`)

## Design

| Decisão | Alternativa considerada | Motivo |
|---|---|---|
| Exigir que um cadastro venha depois do outro | Bastar o mesmo documento e o mesmo objeto | Lote e divisão por unidade têm os dois iguais |
| Um par em dúvida derruba o grupo | Ligar só os pares claros | Na dúvida, o registro continua na soma |
| Valor e processo iguais valem como o mesmo objeto | Só o texto do objeto | O órgão reescreve o objeto de um ano para o outro |
| Conta o registro mais antigo | O de maior valor | É a regra da 051: valor na assinatura |

## Casos de borda

- Dois registros abertos ao mesmo tempo, mesmo com documento e objeto iguais → contam os dois.
- Anterior executado inteiro e outro no mesmo exercício → contam os dois.
- Primeiro cadastro parcial, bem menor que o seguinte de outro exercício → conta o primeiro.
- Par SIGEF de uma obra inativada → volta a contar. Não há caso na carga de 27/12/2026.

## Fora do escopo

- Registros sem número de documento legal.
- Trocar o valor original pelo valor de assinatura conferido (exceção registrada na
  [[021-levantamento-outliers-valor-extremo]], ainda não aplicada).

## Referências de código

- `dbt/models/intermediate/int_contratos_recadastro.sql`, `dbt/models/staging/stg_contratos.sql`.
- `api/webembed/templates/metodologia.html`.
