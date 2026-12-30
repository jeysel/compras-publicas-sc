# Tasks — Spec 057 (atualização mensal em um comando)

Status: [ ] draft  [ ] aprovado em 28/12/2026  [x] em execução  [ ] concluído

A T2 só começa depois da correção dos contratos antigos com o valor original trocado, que é outra entrega.
Tudo até a T10 roda na estação, em cópia local.

### T1 — Viabilidade
Nível: baixo (leitura da fonte e cópias descartáveis).
Caminhos: nenhum.
Aceite:
- [x] Arquivo de contratos baixado do portal, com as 51 colunas e todos os contratos do SIGEF da base.
- [x] Trocas de valor original medidas entre duas cargas.
- [x] Conta da ficha testada nas fichas já lidas.
- [x] Montagem ao lado, troca e volta com a API no ar, sem erro.
- [x] Virada de ano simulada nos cenários A e B.
- [x] **Ponto de parada:** spec revisada e decisões tomadas.

### T2 — Valor original fixo (R27 a R36)
Nível: alto (define o valor que entra nas somas).
Caminhos: `ingest/`, `dbt/`.
Aceite:
- [x] Original trocado na fonte: o valor na assinatura e as somas não mudam, e o contrato entra na lista.
- [x] Atualizado, situação ou fim trocados na fonte: a correção já feita continua valendo, por teste, para cada
  tipo de correção e para as exceções de valor.
- [x] Conta da ficha, por teste:
  - 2026CT000965 fecha pela primeira conta, em R$ 132.919,56;
  - um caso que só fecha pela segunda;
  - um centavo de diferença, resultado zero e resultado negativo não são aceitos;
  - um caso que só fecharia em outra data não é aceito.
- [x] Contrato de vários anos, por teste: com documento, sem documento e com renovação na ficha, e com dúvida. No
  último, o valor não muda e o contrato fica na lista.
- [x] 2021CT000206 conta R$ 6.840.000,00, e uma carga nova não desfaz isso.
- [x] Mesmo número e unidade com outra gestão: o registro anterior não é sobrescrito.
- [x] Repetir a mesma carga não muda nada.
- [x] Com os dados de hoje e sem carga nova, as somas do site ficam iguais, centavo por centavo.

### T3 — Data de cada sistema (R21 a R25)
Nível: alto.
Caminhos: `ingest/`, `dbt/`.
Aceite:
- [x] Período até o dia do download, com registros → a data avança para a do download.
- [x] Sistema vazio no período inteiro → a data não avança e nenhum registro some.
- [x] Arquivo só de anos anteriores → contratos atualizados, data igual.
- [x] Download em um dia e gravação em outro → vale a do download.
- [x] Assinatura posterior à data do download → fora das somas, e dentro quando a data a alcança.
- [x] Os cinco casos repetidos com download em 31 de janeiro.

### T4 — Bens e serviços e obras com datas próprias (R48 a R51)
Nível: alto (muda a página inicial).
Caminhos: `dbt/`, `api/`, `web/`.
Aceite:
- [x] Cenários A e B refeitos, com telas conferidas por código e testes.
- [x] Nenhuma comparação usa períodos diferentes para o mesmo sistema, por teste.
- [x] Antes da primeira carga do ano, não aparece ano vazio.
- [x] SICOP sem dados em 31 de março e em 1º de abril: antes espera, depois muda com aviso, por teste.
- [x] **Ponto de parada:** telas revisadas.

### T5 — Download (R13 a R20)
Nível: médio.
Caminhos: `ingest/`.
Aceite:
- [x] Teste com servidor local: 5xx tenta até três vezes; 401, 403, 429, 444 e verificação humana param tudo no
  primeiro pedido.
- [x] Retomada sem baixar de novo o que já foi validado.
- [x] Coluna ausente impede a gravação; coluna nova aparece no resumo.
- [x] Texto em Windows-1252 lido sem caractere de controle.
- [x] Os meses pedidos em janeiro, março, abril e dezembro, por teste.
- [x] Mensagem de erro sem o valor da célula, por teste.
- [x] Fichas lidas uma por vez, com as mesmas regras de parada.

### T6 — Pastas, acervo e trava (R4, R7 a R12)
Nível: médio.
Caminhos: `ingest/`.
Aceite:
- [x] Acervo criado por cópia, com todos os hashes iguais e os originais no lugar.
- [x] Raiz dentro de repositório git ou legível por outros usuários é recusada.
- [x] Execução interrompida em cada etapa é retomada do ponto certo.
- [x] Limpeza lista e só apaga com confirmação; as duas últimas concluídas ficam.

### T7 — Resumo (R36 a R39)
Nível: médio.
Caminhos: `ingest/`.
Aceite:
- [x] Um caso de cada item do corpo e do topo, com base fictícia.
- [x] Contrato que muda de regra só por um registro vizinho aparece.
- [x] Nenhum nome, CPF ou objeto no resumo e nos logs, por teste.

### T8 — Montar ao lado e trocar (R40a a R44)
Nível: alto.
Caminhos: `dbt/`, `ingest/`.
Aceite:
- [x] `dbt run` e `dbt test` nos esquemas novos, inclusive os testes que procuram o esquema pelo nome.
- [x] A API lê as tabelas novas com o papel só de leitura, e continua lendo depois de outro `dbt run`.
- [x] Pouco espaço livre, no banco, no backup ou na estação: para antes de gravar.
- [x] Trava ocupada: a troca desiste e nada muda.
- [x] Falha provocada em cada etapa antes da troca: o site e as tabelas brutas ficam como estavam.

### T9 — Desfazer (R46 e R47)
Nível: alto.
Caminhos: `ingest/`.
Aceite:
- [x] Volta completa na cópia local: hash das tabelas brutas, somas e datas iguais às de antes.
- [x] Acervo na versão anterior.
- [x] Volta pelo backup testada uma vez, com o tempo anotado.

### T10 — Ensaio completo
Nível: médio (cópia local).
Caminhos: `docs/`.
Aceite:
- [x] Atualização inteira contra uma cópia local no papel de produção: com "não", sem resposta e com "sim".
- [x] Tempo de cada etapa anotado na spec.
- [x] **Ponto de parada:** resumo e tempos revisados.

### T10a — Caminho da produção (R40 a R46)
Nível: alto (é o que a primeira carga real vai usar).
Caminhos: `ingest/`, `docs/`, `.github/workflows/`.
Aceite, por teste do comando com dois servidores:
- [x] O banco temporário do backup nasce na estação; mesmo servidor nos dois lados é recusado.
- [x] `preparar`, `aplicar` e `desfazer` recusam o servidor de destino como cópia local, mesmo por `localhost`.
- [x] A volta remove as tabelas criadas na gravação, a retomada chega ao fim e o `desfazer` parte do mesmo ponto.
- [x] Cópia de trabalho diferente da origem é recusada.
- [x] A conferência do site espera a memória da API e para na hora com 403, 429 e 444.
- [x] Sem papel de leitura, ou com um que não lê tudo, a troca não acontece.
- [x] Processo interrompido depois de gravar ou depois de trocar: o comando diz o que fazer ou segue do ponto certo.
- [x] Execução começada em um destino não continua em outro.
- [x] Testes de `internal/mensal`, `internal/sink` e `cmd/ingest` com banco no CI.

### T11 — Primeira atualização em produção
Depende de aprovação própria.
Nível: alto (produção).
Caminhos: `deploy/`.
Aceite:
- [x] Backup restaurado e comparado na estação.
- [x] Produção com os mesmos números do resumo.
- [x] Páginas conferidas no endereço público.

Feita em 30/12/2026, só com contratos. Os tempos, o que ficou de fora e as melhorias estão na
[spec](spec.md#primeira-carga-em-produção-30122026).
