# Tasks — Spec 055 (empenhado e pago por contrato e por ano)

Status: [ ] draft  [ ] aprovado  [x] em execução  [ ] concluído

T1 a T8 prontas: empenhado e pago estão em produção desde 28/12/2026. Falta a T9, o subcomando de
download (fase 4).

### T1 — Prova: arquivos de empenho dos Dados Abertos
Nível: baixo (só leitura, arquivos fora do repositório).
Caminhos: nenhum.
Aceite:
- [x] Seis arquivos anuais (2021 a 31/08/2026) baixados, um por vez, com endereço, data, tamanho e hash.
- [x] 947.216 linhas com 34 colunas; nenhuma malformada e nenhuma com data fora do ano.
- [x] Emissão e Reforço vêm positivos; Anulação e Estorno vêm negativos.
- [x] Secretaria da Saúde presente nos seis anos.

### T2 — Prova: cruzamento com a base completa
Nível: baixo (só leitura).
Caminhos: nenhum.
Aceite:
- [x] Casamento por ano, separado em SIGEF e SICOP, com a base de 107.630 registros.
- [x] Raiz do documento do credor comparada com a do contratado.
- [x] Obras empenhadas em outra unidade gestora medidas.
- [x] Linhas com modalidade de licitação e sem contrato medidas, por ano.
- [x] Soma dos arquivos comparada com 160 fichas oficiais de contratos encerrados.

### T3 — Prova: amostras do Portal da Transparência
Nível: baixo (um pedido por vez).
Caminhos: nenhum.
Aceite:
- [x] Pagamentos de janeiro de 2016, 2018, 2020 e 2022 e empenhos de janeiro de 2016 e 2020 lidos.
- [x] Número do contrato preenchido desde 2016.
- [x] Casamento medido, com e sem a unidade gestora do empenho original.

### T4 — Arquivos da primeira carga (R1 a R7)
Nível: baixo (só leitura na fonte, arquivos fora do repositório).
Caminhos: nenhum.
Aceite:
- [x] Todos os meses do período baixados e validados, com endereço, data, tamanho e hash no manifesto.
- [x] Regra R14 medida nos pagamentos, por ano, em linhas e em valor, com o que sobra sem ligação.
- [x] **Ponto de parada:** se a cobertura de obras for baixa em algum ano, mostrar antes de incluir obras no resumo desse ano. As obras de 2026 entram, com aviso na tela: o que falta é quase todo de obras que ainda não estão na base.
- [x] Nenhum arquivo baixado aparece em `git status`.

### T5 — Carga (R8 a R12)
Nível: alto (tabelas novas no banco).
Caminhos: `ingest/`, scripts de criação das tabelas.
Aceite:
- [x] A carga lê os arquivos originais do manifesto e recusa arquivo com hash diferente.
- [x] A unidade gestora do documento e a do empenho original ficam em colunas separadas.
- [x] Carregar o mesmo período duas vezes dá o mesmo resultado.
- [x] Arquivo com coluna ausente, linha malformada ou data fora do período é recusado, e o banco não muda.
- [x] Data fora do mês só entra com exceção registrada no manifesto, igual ao arquivo e no mesmo ano, por teste.
- [x] As tabelas não têm coluna de nome, documento, histórico nem observação.
- [x] Memória máxima de 256 MiB medida. Com os 264 arquivos, 52 MiB em 55 segundos.

### T6 — Modelo (R13 a R20)
Nível: alto.
Caminhos: `dbt/`.
Aceite:
- [x] Total carregado = total ligado + total sem ligação, por etapa, ano e sistema.
- [x] Mês faltante no meio do período faz o teste falhar.
- [x] Todas as linhas de empenhado têm ano, e nenhum modelo soma os anos.
- [x] As somas atuais do site ficam iguais antes e depois.
- [x] `dbt run` medido com os limites do Job, em até 300 segundos: 89 segundos.
- [x] Pago comparado com as fichas oficiais já lidas: 424 de 424 iguais no SIGEF e 10 de 10 nas obras.
- [x] **Ponto de parada:** a comparação foi revisada e aprovada. A T7 só começa depois.

### T7 — API e telas (R21 a R28)
Nível: médio.
Caminhos: `api/`, `web/`, `dbt/` (resumo do ano e período coberto).
Aceite:
- [x] Sem pagamentos carregados, a ficha e o ano não mostram empenhado nem pago.
- [x] A coluna "Empenhado no ano" aparece só na ficha e não tem total na tela, na API nem no CSV.
- [x] Contrato com período incompleto mostra o período coberto, sem total.
- [x] A Metodologia traz as três etapas da despesa e os limites da spec.
- [x] Telas conferidas em 390 e 1.280 pixels, nos temas claro e escuro.
- [x] 10 fichas da tela e os 11 anos iguais a uma consulta à parte no banco.
- [x] As somas do site continuam iguais, por teste.
- [x] **Ponto de parada:** as telas foram revisadas e aprovadas.

### T8 — Publicação
Nível: alto (produção).
Caminhos: `deploy/`.
Aceite:
- [x] Aprovação registrada, backup restaurado na estação, `dbt run` e `dbt test` sem falha.
- [x] O `dbt run` com os modelos novos terminou antes de a API subir: ela lê tabelas que não existiam em produção.
- [x] Empenhado e pago foram ao ar juntos, conferidos no endereço público.

### T9 — Subcomando de download (fase 4)
Não bloqueia T5 a T7.
Nível: médio.
Caminhos: `ingest/`.
Aceite:
- [ ] O subcomando baixa um mês por vez, pula o que já foi validado e continua de onde parou.
- [ ] Teste com servidor local: 5xx tenta de novo até três vezes; 401, 403, 429 e 444 param tudo.
