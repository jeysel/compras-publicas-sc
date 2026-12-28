# Tasks — Spec 056 (ramo pela classificação oficial)

Status: [ ] draft  [ ] aprovado  [x] em execução  [ ] concluído

### T1 — Leitor e testes com servidor local
Nível: baixo (não acessa a fonte nem o banco).
Caminhos: `ingest/`.
Aceite:
- [x] `go test -race ./...` em `ingest/` → sem falha.
- [x] Um pedido por vez, com a pausa contada depois da resposta.
- [x] 401, 403, 404, 429, 444, redirecionamento e verificação humana param no primeiro pedido.
- [x] Mês pronto não é relido; mês que não bate é relido e, se continuar assim, fica pendente.
- [x] Nome de fiscal e de credor não aparece em arquivo, log nem erro.

### T2 — Rascunho da tabela de códigos e amostra da medição
Nível: baixo (só documentação).
Caminhos: `docs/specs/056-ramo-pela-classificacao-oficial/`.
Aceite:
- [x] 38 códigos com nome, tipo e ramo proposto.
- [x] Amostra da medição escolhida antes das regras, com SHA-256 na spec.

### T3 — Leitura da fonte
Só começa com aviso de que a outra leitura do mesmo portal terminou.
Nível: médio (cerca de 3.200 pedidos).
Caminhos: nenhum (arquivos fora do repositório).
Aceite:
- [ ] Um mês lido e conferido antes dos outros: total, campos do arquivo e data que o filtro usa.
- [ ] 132 meses prontos, ou os pendentes listados com o motivo.
- [ ] Nomes dos códigos pedidos uma vez.

### T4 — Medidas para revisão
Nível: baixo (cópia local).
Caminhos: nenhum.
Aceite:
- [ ] Cobertura por ano, em contratos e valor, com explicação dos que ficaram sem código.
- [ ] Tabela por código: nome, contratos, valor, ramo proposto, tipo e percentual que já cai nesse ramo.
- [ ] Nos específicos, os 10 maiores contratos em que o texto indica outro ramo.
- [ ] Mudança por ramo, em contratos e valor, e na página inicial.
- [ ] **Ponto de parada:** a tabela de códigos foi revisada e aprovada.

### T5 — Regra no dbt, API e Metodologia
Depende da aprovação no ponto de parada da T4.
Nível: alto (muda a página de ramos).
Caminhos: `ingest/`, `dbt/`, `api/`, `web/`.
Aceite:
- [ ] A soma dos ramos é igual ao total do site, por teste do dbt.
- [ ] Sem nenhum código guardado, a carga termina e todos os ramos vêm do texto.
- [ ] A origem do ramo está na tabela e na ficha.
- [ ] `dbt run` medido com os limites do Job, em até 300 segundos.

### T6 — Medição
Nível: médio.
Caminhos: `api/webembed/templates/metodologia.html`.
Aceite:
- [ ] CSV com número, objeto e ramo aplicado dos 300 contratos, sem nome de pessoa física e com os
  textos omitidos mantidos assim.
- [ ] **Ponto de parada:** o CSV foi revisado.
- [ ] Acerto dos 200 sorteados e dos 100 maiores publicado em separado.
