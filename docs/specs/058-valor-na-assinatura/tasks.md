# Tasks — Spec 058 (valor na assinatura e contratos de vários anos)

Status: [ ] draft  [ ] aprovado  [x] em execução  [ ] concluído

### T1 — Leitor de fichas e cálculo
Nível: médio (acessa a fonte, um pedido por vez).
Caminhos: `ingest/`.
Aceite:
- [x] `go test -race ./...` em `ingest/` → sem falha, com as duas contas, o documento e o prazo em teste.
- [x] Recusa da fonte para no primeiro pedido, e a leitura recomeça de onde parou.
- [x] Nome e CPF não aparecem em arquivo, log nem erro.
- [x] Piloto de 20 fichas conferido campo a campo antes do resto.

### T2 — Leitura e correções
Nível: alto (muda valores do site).
Caminhos: `dbt/models/staging/stg_ficha_assinatura.sql`.
Aceite:
- [x] Todas as fichas da R1 lidas, com resultado e motivo.
- [x] Contas refeitas por um caminho separado do código principal, sem diferença.
- [x] Os 30 maiores ajustes e 20 sorteados lidos um a um.
- [x] Nenhum valor na assinatura negativo, zero ou maior que o original publicado sem explicação.

### T3 — Regra no dbt
Nível: alto.
Caminhos: `dbt/`.
Aceite:
- [x] `dbt run` com os limites do Job → até 600 segundos (97 segundos); `dbt test` → sem falha.
- [x] Testes: correção que persiste (original, atualizado, situação, data); equivalente com 12, 13, 24 e 60
  meses, sem prazo e obra; anos, ramos, órgãos e empresas somam o total.
- [x] Número de contratos na soma igual ao de antes, por ano.

### T4 — API e telas
Depende da T3. Vai em outro PR.
Nível: médio.
Caminhos: `api/`, `web/`.
Aceite:
- [x] Testes da API e do site sem falha, computador e 390 px, tema claro e escuro.
- [x] A API publicada funciona com as tabelas novas.
- [x] Telas iguais a um cálculo feito direto nos arquivos de origem.

### T5 — Parada para revisão
Nível: baixo.
Caminhos: nenhum.
Aceite:
- [ ] Total antes e depois, maiores ajustes, equivalente por ano e casos que não fecharam entregues.

### T6 — Publicação
Só depois da aprovação da T5.
Nível: alto (produção).
Caminhos: nenhum.
Aceite:
- [ ] Backup com restauração testada; pipeline antes da API; totais de produção iguais aos aprovados.
- [ ] Site público conferido.
