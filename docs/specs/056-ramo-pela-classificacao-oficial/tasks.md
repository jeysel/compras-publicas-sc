# Tasks — Spec 056 (ramo pela classificação oficial)

Status: [ ] draft  [ ] aprovado  [ ] em execução  [x] concluído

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
- [x] Piloto com dois meses seguidos. A leitura para, e só segue se tudo bater:
  - nenhum contrato aparece nos dois meses. Se aparecer, o filtro pega contratos vigentes, e não os
    iniciados no mês, e a leitura por mês precisa mudar;
  - o total de cada mês é igual ao de contratos únicos. Se a fonte repetir linhas, a conferência é
    ajustada antes de seguir;
  - o tempo por página foi medido, e a duração, recalculada.
- [x] 132 meses prontos, com 78.370 contratos. Em três deles a fonte repete um contrato que tem dois
  contratados, com o mesmo código (R4a).
- [x] Nomes dos códigos pedidos uma vez.

### T4 — Medidas para revisão
Nível: baixo (cópia local).
Caminhos: nenhum.
Aceite:
- [x] Cobertura por ano, em contratos e valor, com explicação dos que ficaram sem código.
- [x] Tabela por código: nome, contratos, valor, ramo proposto, tipo, ramos aceitos do texto e
  percentual que já cai nesse ramo.
- [x] Contratos e valor do código 192, para avaliar um ramo próprio.
- [x] Nos específicos, os 10 maiores contratos em que o texto indica outro ramo.
- [x] Mudança por ramo, em contratos e valor, e na página inicial.
- [x] **Ponto de parada:** a tabela de códigos foi revisada e aprovada, com o 940 como amplo.

### T5 — Regra no dbt, API e Metodologia
Depende da aprovação no ponto de parada da T4.
Nível: alto (muda a página de ramos).
Caminhos: `ingest/`, `dbt/`, `api/`, `web/`.
Aceite:
- [x] Os quatro contratos do contexto são casos de teste, com o ramo esperado da spec.
- [x] Código amplo com ramo do texto fora da lista fica com o ramo da tabela, por teste.
- [x] A soma dos ramos é igual ao total do site, por teste do dbt.
- [x] Sem nenhum código guardado, a carga termina e todos os ramos vêm do texto.
- [x] A origem do ramo está na tabela e na ficha.
- [x] `dbt run` medido com os limites do Job, em até 300 segundos: 90 segundos na
  estação.

### T6 — Medição
Nível: médio.
Caminhos: `api/webembed/templates/metodologia.html`.
Aceite:
- [x] CSV com número, objeto e ramo aplicado dos 300 contratos, sem nome de pessoa física e com os
  textos omitidos mantidos assim.
- [x] **Ponto de parada:** o CSV foi revisado.
- [x] Resultado por grupo registrado na spec, e texto simples na Metodologia.
- [x] Correções da R12a com casos de teste, e contratos que mudaram conferidos.

### T7 — Publicação
Nível: alto (produção).
Aceite:
- [x] Backup do banco restaurado e comparado.
- [x] Carga dos códigos com piloto de um mês, sem mudança em `raw.contratos`.
- [x] `dbt run` e `dbt test` sem falha antes de a API subir.
- [x] Soma dos ramos igual ao total, totais por ano iguais aos da cópia local e 424 contratos iguais às
  fichas oficiais.
- [x] Páginas, fichas e CSV conferidos no endereço público.
