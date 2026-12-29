# Tasks — Spec 059 (assinado e pago por ano)

Status: [ ] draft  [ ] aprovado  [ ] em execução  [x] concluído

### T1 — Dados
Nível: médio.
Caminhos: `dbt/`.
Aceite:
- [x] Assinado e pago por ano somam o total da página de cada empresa e órgão, sem pular ano.
- [x] Vigência em um ano, em três, começando em 31/12, terminando em 01/01, sem fim, com fim antes do início
  e não iniciada, em teste.
- [x] Alterações por ano somam a linha da conta, no centavo.
- [x] `dbt run` com os limites do Job → até 600 segundos (99 segundos); `dbt test` → sem falha.
- [x] Total, totais por ano, página inicial e destaques iguais aos de antes.

### T2 — API e telas
Nível: médio.
Caminhos: `api/`, `web/`.
Aceite:
- [x] Testes da API e do site sem falha.
- [x] Computador e 390 px, tema claro e escuro, sem rolagem lateral.
- [x] A API publicada funciona com as tabelas novas; a nova não muda nenhum campo que já existia.

### T3 — Conferência
Nível: médio.
Caminhos: nenhum.
Aceite:
- [x] Empresas, órgãos e contratos da amostra iguais a um cálculo feito direto nos arquivos de origem.
- [x] Fichas da empresa de referência lidas, sem mudar nenhum valor.

### T4 — Parada para revisão
Nível: baixo.
Caminhos: nenhum.
Aceite:
- [x] Relatório e capturas entregues.

### T5 — Publicação
Só depois da aprovação da T4.
Nível: alto (produção).
Caminhos: nenhum.
Aceite:
- [x] Backup com restauração testada; pipeline antes da API; totais de produção iguais aos aprovados.
- [x] Site público conferido.
