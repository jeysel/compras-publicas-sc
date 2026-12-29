# Tasks — Spec 064

## Investigação e classificação
- [x] Reexecutar busca de candidatos com documento legal normalizado na base local
- [x] Conferir os casos críticos, fichas em cache e documentos disponíveis
- [x] Classificar todos os candidatos segundo a regra estrita (incluindo amostra de 30 menores que R$ 500 mil)
- [x] Revisar as 14 exceções de `maior_cadastro` da spec 062 (apenas relatório, sem alterar)

## dbt
- [x] Criar `dbt/models/intermediate/int_contratos_recadastro.sql` e documentar em `schema/int_recadastro.yml`
- [x] Integrar `int_contratos_recadastro` em `int_contratos_valor.sql`, `mart_contrato.sql` e `mart_contrato_execucao_ano.sql`
- [x] Adicionar testes de unidade em `dbt/models/intermediate/schema/int_recadastro.yml` cobrindo todos os cenários
- [x] Rodar `dbt run` e `dbt test` na base local sem erros nem avisos (339/339 testes passando)

## API, frontend e textos
- [x] Suportar `motivo_fora = 'outro_numero'` ("Continuaram em outro número") e mensagem de recadastro na ficha do contrato
- [x] Conferir `api/internal/site/cadastro_tardio_lista.go` (nenhum destino de recadastro constava na lista; lógica já delega ao primeiro cadastro)
- [x] Ajustar tabela "Forma de contratação" ("Não informado" por último + nota de obras quando aplicável)
- [x] Atualizar título de `/ramos` para "Em que o Estado contrata"
- [x] Atualizar `api/webembed/templates/metodologia.html`
- [x] Rodar testes Go e frontend (`npm test && npm run build`)

## Validação e PR
- [x] Conferir totais por ano, ramo, órgão, empresa e forma de contratação no centavo
- [x] Conferir total pago inalterado e manchete/destaques antes e depois
- [x] Exportar CSV de candidatos (sem dados pessoais)
- [x] Abrir PR e aguardar CI verde
- [x] Publicar em produção e conferir o site público
