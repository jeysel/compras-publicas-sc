# Tasks — Spec 053 (fora da soma)

Status: [ ] draft  [ ] aprovado  [ ] em execução  [x] concluído

### T1 — Regras no dbt
Nível: alto (muda todas as somas do site).
Caminhos: `dbt/`.
Aceite:
- [x] `dbt build` com o seed do CI → sem falha.
- [x] `dbt run` e `dbt test` em uma cópia da base completa → sem falha.
- [x] Totais por ano, destaques e dez maiores fornecedores comparados antes e depois.

### T2 — API
Nível: médio.
Caminhos: `api/internal/site/`, `api/internal/httpapi/integration_test.go`.
Aceite:
- [x] `go test -race -tags=integration ./...` → `ok`.

### T3 — Telas e Metodologia
Nível: médio.
Caminhos: `web/`, `api/webembed/templates/`.
Aceite:
- [x] `npm test` e `npm run build` → sem falha.
- [x] 10 telas em 390, 768 e 1280 px, nos dois temas: sem erro de console e sem estouro horizontal.

### T4 — Staging e produção
Nível: alto. Depende de aprovação. As marts são atualizadas antes da API, que lê as colunas novas.
Caminhos: `deploy/k8s/overlays/`.
Aceite:
- [x] Números do site iguais aos da comparação da T1.
- [x] Contagem da aba igual à da Metodologia.
