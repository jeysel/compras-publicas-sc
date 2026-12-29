# Tasks — Spec 060 (alterações por ano em mais contratos e gráfico menos repetitivo)

Status: [ ] draft  [ ] aprovado  [ ] em execução  [x] concluído

### T1 — Gerador de fichas e dados (ingest e dbt)
Nível: médio.
Caminhos: `ingest/`, `dbt/`.
Aceite:
- [x] `ingest gerar-assinatura` grava `alteracoes` para os contratos com resultado `certo` (exceto total lido no documento) com pelo menos uma alteração de valor ou prazo, sem alterar linhas existentes de `assinatura`, `original_alterado` ou `prazo`.
- [x] `mart_contrato` ignora `tipo = 'alteracoes'`; nenhum contrato muda de valor, prazo, equivalente, prorrogado ou aviso.
- [x] `mart_contrato_assinatura` inclui os novos contratos com `fl_corrigido = false`, `fl_conta_fecha` verificando o valor atualizado e o original, excluindo empenhado e documento.
- [x] Testes unitários no dbt cobrem: original certo em vários anos, um ano só, só de prazo, soma negativa, sem alteração, soma que não fecha, atualizado que mudou depois da leitura, contrato em dúvida e não alteração de `mart_contrato`.
- [x] `dbt run` em até 600 s com limites do Job (97 s); `dbt test` verde; totais iguais a 57.660 contratos e R$ 37.717.739.826,28.
- [x] 2021CT001654 e 2021CT000206 conferem no centavo.

### T2 — API e Metodologia
Nível: médio.
Caminhos: `api/`.
Aceite:
- [x] Campo `alteracoes_da_ficha` adicionado no fim de `Ficha`; nenhum campo existente apagado ou renomeado.
- [x] A API atual em produção funciona contra as tabelas novas.
- [x] Texto da Metodologia atualizado sem citar quantidade.
- [x] `go test -race ./...` (ingest) e `go test -race -tags=integration ./...` (api) verdes.

### T3 — Telas (alterações por ano e gráfico menos repetitivo)
Nível: médio.
Caminhos: `web/`.
Aceite:
- [x] Página do contrato exibe "Alterações por ano" para `alteracoes_da_ficha` sem "Como chegamos", inclusive para 1 ano só, com "Ver as alterações" fechada por padrão; contratos corrigidos inalterados.
- [x] Gráfico troca textos verticais por "–" na base com legenda única; desenha só assinado quando não há pagamento; omite gráfico quando há no máximo 1 barra.
- [x] Tabela agrupa anos parados consecutivos (sem contrato novo, sem vigência, sem pagamento), mantendo linha própria para vigência, pagamento e ano em curso.
- [x] Frase agrupa 3+ anos consecutivos e trata intervalos separados.
- [x] Testes unitários no `web/` cobrem todos os cenários; sem rolagem lateral em 390 px conferido por código; `npm test` e `npm run build` verdes.

### T4 — PR, CI e publicação
Nível: alto (produção).
Caminhos: nenhum.
Aceite:
- [x] PR único aberto com CI verde e todas as condições da seção 4 cumpridas (PR #68).
- [x] Merge, backup com restauração testada (`pre_pr68_20261229_084550.dump`), promoção do pipeline (`6305d84`, `dbt run` 210 s, `dbt test` 314/314), conferência de totais, staging e produção da API (`38ba210`), conferência no site público (1 pedido por vez, 2 s, `AceiteProducao/1.0`).
- [x] Registro no `infra` (`docs/manutencao/2026-12.md` e `docs/estado.md`, commit `b712478`), PR só de documentação marcando spec 060 como publicada aberto.
