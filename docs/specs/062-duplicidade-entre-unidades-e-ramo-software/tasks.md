# Tasks — Spec 062

## T1. Parte A — Contratos em duas unidades
- [x] Criar `dbt/models/staging/stg_unidades_sucessoras.sql` com a lista versionada de pares de unidades, período e prova.
- [x] Criar `dbt/models/intermediate/int_contratos_mudanca_unidade.sql` com pareamento 1-para-1, resolução de cadeia de 3+ unidades e classificação (`repetido`, `saldo_transferido`, `renovacao`, `anos_diferentes`, `duvida`).
- [x] Integrar em `int_contratos_valor.sql`, `mart_contrato.sql` (novas colunas no fim) e `mart_contrato_execucao_ano.sql` (junção de pago e empenhado sem dobrar).
- [x] Atualizar API (`api/internal/site/`) e telas (`web/src/`) para o motivo `mudou_unidade` e link bidirecional entre registro antigo e novo.

## T2. Parte B — Ramo de software (código 184)
- [x] Atualizar `dbt/macros/ajuste_de_ramo.sql` e `dbt/models/staging/stg_classificacao_ramo.sql` para o código 184.
- [x] Conferir `2021CT001654`, 30 maiores que mudam, 20 sorteados e a amostra da spec 056.

## T3. Parte C — Aviso sobre pagamentos sem número de contrato
- [x] Versionar a lista de unidades (`480091` até 2022 e `150001` até 2019) na API (`aviso_pagamento` no fim de `OrgaoResumo` e `Ficha`).
- [x] Exibir o aviso na página do órgão (junto do gráfico), na página do contrato (junto do pago) e na Metodologia.

## T4. Metodologia, testes e conferência
- [x] Atualizar `api/webembed/templates/metodologia.html` (regra de mudança de unidade, aviso de pagamento e seção de correções).
- [x] Escrever testes unitários/integração no dbt, API e frontend para todos os cenários da spec 062.
- [x] Rodar `dbt run`, `dbt test`, testes da API e do site, verificar compatibilidade com a API em produção e executar conferência independente direta da fonte.
