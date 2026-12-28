# Tasks — Spec 051 (modelo de dados do site novo)

Status: [ ] draft  [ ] aprovado  [ ] em execução  [x] concluído em 27/12/2026

O dono do repositório autorizou commit, push e abertura do PR nesta spec. Merge e
execução em produção esperam a aprovação do PR.

### T1 — Classificação, valores e texto no staging
Nível: médio (as marts atuais leem o mesmo modelo).
Caminhos: `dbt/models/staging/`, `dbt/macros/`, `dbt/dbt_project.yml`.
Aceite:
- [x] `dbt test -s "stg_contratos,test_type:unit"` → 5 testes, `PASS` (dois de R20 a R22, com casos fictícios).
- [x] `dbt test -s assert_marts_sem_pessoa_determinada assert_marts_sem_nome_de_pessoa_fisica` → `PASS`.
- [x] Colunas das marts atuais iguais antes e depois, em cópia da base real.

### T2 — Repetidos, recadastro, órgãos e ramo
Nível: alto (define o que sai dos totais).
Caminhos: `dbt/models/intermediate/`, `dbt/macros/`, `dbt/tests/`.
Aceite:
- [x] Cópia da base real → 252 repetidos e 399 recadastros (regra trocada na T6).
- [x] `dbt test -s assert_ramo_amostra_rotulada` → `PASS`.

### T3 — Marts do site novo
Nível: médio (só tabelas novas).
Caminhos: `dbt/models/marts/`, `dbt/tests/`.
Aceite:
- [x] `dbt test -s assert_site_novo_somas_batem` → `PASS`.
- [x] Soma de 2026 e do mesmo período de 2025 igual à de uma consulta escrita à
  parte, direto em `raw.contratos`.

### T4 — Data de carga por sistema no `ingest`
Nível: baixo.
Caminhos: `ingest/internal/sink/`.
Aceite:
- [x] `go test -tags=integration ./internal/sink` → `ok`.

### T5 — Produção
Nível: alto. Depende da aprovação do PR.
Caminhos: nenhum neste repositório.
Aceite:
- [x] Backup feito e restauração testada.
- [x] `dbt run` e `dbt test` sem falha; `mart_corte` com o corte esperado.
- [x] Site atual conferido página por página.

### T6 — Renovações e saldos (R3, R4, R7, R8 e R23 a R26)
Nível: alto (muda todas as somas do site). A aplicação em produção depende da aprovação do PR.
Caminhos: `dbt/`, `api/`, `web/`, `docs/`.
Aceite:
- [x] `dbt run` e `dbt test` em cópia da base completa → sem falha; `dbt run` com os limites do Job em menos de 300 s.
- [x] Contados + fora da soma + atas + depois do corte = total de registros.
- [x] `go test -tags=integration ./...`, `npm test` e `npm run build` → sem falha.
- [ ] Pipeline aplicado antes da API, que lê as colunas novas.
