# Tasks — Spec 055 (recadastro em dobro)

Status: [ ] draft  [ ] aprovado  [x] em execução  [ ] concluído

### T1 — Regra no dbt
Nível: alto (muda somas do site).
Caminhos: `dbt/`.
Aceite:
- [x] `dbt build` com o seed do CI → sem falha.
- [x] `dbt run` e `dbt test` em uma cópia da base completa → sem falha.
- [x] Só mudam de lugar registros que passam a "recadastro" ou "inativo".
- [ ] Grupos acima de R$ 5 milhões revisados pelo dono antes do merge.

### T2 — Metodologia
Nível: baixo.
Caminhos: `api/webembed/templates/metodologia.html`.
Aceite:
- [x] Regra e correção descritas; `go test ./...` → `ok`.

### T3 — Produção
Nível: alto. Depende de aprovação. Primeiro o pipeline, depois a API.
Caminhos: `deploy/k8s/overlays/`.
Aceite:
- [ ] Números do site iguais aos da comparação da T1.
