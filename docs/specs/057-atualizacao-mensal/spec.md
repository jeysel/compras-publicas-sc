# Spec 057 — Atualização mensal em um comando

## Tipo
[x] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

Spec e decisões aprovadas em 28/12/2026 e atualizadas em 29/12/2026 após a publicação das specs 058 a 065. Código e modelos dbt publicados em 29/12/2026. Primeira carga em produção (T11) em 30/12/2026, só com contratos. A de empenhos e pagamentos fica para o fim de janeiro de 2027.

## Resumo
Um comando baixa os dados do mês, confere tudo em uma cópia local, mostra um resumo e, só depois de um
"sim", atualiza o site.

## Contexto
Hoje a atualização tem três partes manuais: contratos, classificação e documentos de empenho e
pagamento. Cada uma tem o seu arquivo e a sua conferência, e o site pode ficar com uma parte nova e
outra antiga.

Há também um problema de dado. O valor original de um contrato nunca muda: aditivo e alteração mudam só
o valor atualizado. Mas a fonte troca esse campo quando refaz um cadastro (exemplo: 2021CT000206), e a
carga atual grava o valor novo por cima do anterior.

## O que os testes mostraram (28/12/2026)

### Download dos contratos
| Pergunta | Resultado |
|---|---|
| Dá para baixar do portal? | SIGEF, sim: um pedido, 79 MB, 5 segundos |
| Filtro de origem | `todos`: traz as 51 colunas, na mesma ordem do arquivo importado hoje. Só `sigef` traz 39 |
| Filtro de data | É pelo **início** da vigência, não pela assinatura |
| Período que cobre tudo | Início de 01/01/2013 a 31/12/2028: 96.496 contratos, todos os 96.479 da base e 17 novos |
| O que o período do ano corrente perde | Os 17 novos começam em 2027, e contratos antigos também mudam |
| SICOP (obras) | **A lista e o arquivo vêm vazios**, com ou sem filtro de data. Em 06/12/2026 vinham. A ficha de uma obra ainda abre |

As diferenças de texto entre o arquivo e a base são de codificação de caracteres e de edição na fonte.
O arquivo está em Windows-1252; ler como ISO-8859-1 grava travessão e aspas como caracteres de controle.

### Valor original trocado pela fonte
A base atual foi comparada com um arquivo de contratos do fim de março de 2026, pela chave unidade
gestora + gestão + número.

| Medida | Resultado |
|---|---|
| Contratos nos dois | 76.040 |
| Valor original trocado | **633** (0,8%), +R$ 524,4 milhões na soma simples |
| Desses, com a data de inclusão também trocada | **633 de 633** |
| Valor original novo igual ao atual | 227 |
| Contam na soma do site pelo valor original | **395, +R$ 404,1 milhões** |
| Data de inclusão trocada, com ou sem troca do original | 1.211 |
| Fim original trocado | 842 |
| Data de assinatura trocada | 194 |

Os 395 já estão nas somas de hoje. A correção deles é outra entrega.

### A conta da ficha
Entre as fichas oficiais já lidas, em 131 o original publicado é diferente do atualizado menos todas as
alterações. São fichas de contratos grandes, e não uma amostra.

| Conta sobre o original publicado | Fecha no centavo com o atualizado menos todas as alterações |
|---|---|
| Menos todas as alterações positivas ("estrita") | 57 de 131 |
| Menos as positivas até a data de inclusão | 93 de 131 |
| Menos **todas as alterações até a data de inclusão** (regra principal, R30) | **124 de 131** |

A diferença tem explicação: o cadastro refeito já traz as alterações feitas até aquele dia, aumentos e
reduções, e não as posteriores. Das 13 correções do tipo "assinatura" com ficha guardada, 2 passam na
conta estrita. Nas 131 fichas, a estrita não fecha nenhuma que a regra principal já não feche; as 7 que
sobram ficam na lista.

O valor anterior também pode já estar alterado. Em 15 contratos trocados desde março e com ficha lida, a
conta estrita fecha em 7: em 5 dá o valor de março, e em 2 dá um valor menor que o de março.

Três fichas lidas em 28/12/2026 mostram os limites das contas:

| Contrato | Publicado | Mantido | Estrita | Até a data de inclusão | Atualizado menos todas |
|---|---|---|---|---|---|
| 2021CT000206 | 45.580.756,01 | não há | 6.840.000,00 | 6.840.000,00 | 6.840.000,00 |
| 2026CT000965 | 134.713,96 | 132.919,56 | 132.909,57 | 132.919,56 | 132.919,56 |
| 2018CT015401 | 290.812,18 | 267.253,24 | 26.098,80 | 26.098,80 | 26.098,80 |

- No 2026CT000965, a conta até a data de inclusão devolve o valor anterior. A estrita erra por uma alteração
  de R$ 9,99 feita depois do cadastro.
- **Fechar a conta não basta em contrato de vários anos.** No 2021CT000206 as contas fecham em R$ 6,84 milhões,
  e a alteração de janeiro de 2022 tem exatamente esse valor. Poderia ser parcela já prevista. O documento do
  contrato (166/2020) resolveu: valor total de R$ 6.840.000,00 e 12 meses de vigência. A alteração é renovação.
- **O fim original também é trocado no cadastro refeito.** O mesmo contrato aparece com fim em dezembro de 2025.
  Por isso, o prazo publicado não serve de prova.
- No 2018CT015401, o valor mantido também já trazia alterações.

### Correções já feitas
Hoje uma correção deixa de valer quando a fonte muda o valor original, o atual **ou a situação** do
contrato. Das 158 correções, 127 já existiam na base em março. Em 28 delas mudou só o valor atual ou a
situação: se já estivessem corrigidas, a carga as teria desfeito.

### Montar ao lado e trocar
Em cópia local, com a API no ar. O `dbt run` usou os limites do Job; o `dbt test`, duas CPUs e sem os
testes unitários:

| Etapa | Tempo |
|---|---|
| Guardar as tabelas brutas anteriores no próprio banco | menos de 1 s |
| Gravar os contratos | 2 s |
| `dbt run` nos esquemas novos | 95 s |
| `dbt test` nos esquemas novos | 54 s |
| Trocar os esquemas | menos de 0,1 s |
| Voltar os esquemas e as tabelas brutas de contratos | 3 s |

Durante a troca e a volta, a API respondeu 1.405 pedidos, todos com 200. Depois da volta, as tabelas
brutas tinham o mesmo hash de antes. Dois testes de privacidade procuram o esquema `marts` pelo nome e,
nos esquemas novos, passariam sem conferir nada: precisam seguir o nome do esquema.

Falta testar a volta com os documentos recarregados e com o acervo, que ainda não existe (T9).

### Virada de ano
Simulação de uma carga em 31/01/2027, com os contratos de janeiro de 2026 deslocados um ano.

| | Cenário A: os dois sistemas em dia | Cenário B: SICOP parado em 06/12/2026 |
|---|---|---|
| Página inicial | Muda para 2027: 534 contratos, R$ 860,4 milhões, 15% a mais que em janeiro de 2026 | Continua em 2026, até 06/12 |
| `/anos/2027` | Existe | Não existe |
| Fora da soma | Nada | 799 contratos do SIGEF, R$ 549,1 milhões |
| Destaques | "Maior contrato" e "Maior fornecedor" somem até serem conferidos | Iguais aos de hoje |

O cenário B já começou: sem o SICOP, 63 contratos do SIGEF, com R$ 162,5 milhões, esperariam
fora da soma em uma carga de hoje. Com uma data para cada sistema, 2026 iria a 4.501 contratos e
R$ 4.953,1 milhões.
Janeiro também engana por outro motivo: dos 799 contratos de janeiro de 2026, só 364 já estavam no
sistema em 31/01.

## Requirements (EARS)

### Comando
- R1: THE SYSTEM SHALL oferecer um comando que faz, nesta ordem: preparar, baixar e validar, aplicar na
  cópia local, mostrar o resumo, pedir confirmação, fazer backup, gravar, montar, trocar, conferir e
  registrar.
- R2: THE SYSTEM SHALL gravar em produção só depois de a pessoa digitar "sim". Qualquer outra resposta,
  ou nenhuma, encerra sem gravar.
- R3: THE SYSTEM SHALL ter a opção de só baixar e mostrar o resumo.
- R4: IF já houver uma execução em andamento, THEN THE SYSTEM SHALL recusar a segunda. A trava existe na
  estação e no banco.
- R5: THE SYSTEM SHALL dizer em português simples a etapa atual e o tempo estimado.
- R6: Nenhuma senha fica em arquivo, log ou tela. Nenhum nome, CPF, objeto, histórico ou observação fica em
  log, resumo ou mensagem de erro. O erro de validação diz linha e coluna, sem o valor.

### Pastas
- R7: A raiz é configuração local, fora do repositório, com permissão só para o usuário. THE SYSTEM SHALL
  recusar uma raiz dentro de um repositório git.
- R8: Cada execução tem a sua pasta `AAAA-MM-DD`, com arquivos, manifestos, resumo, logs e a etapa em que
  parou. IF a do dia já terminou, THEN a nova é `AAAA-MM-DD-2`. IF parou no meio, THEN o comando pergunta
  se continua ou começa outra.
- R9: O `acervo/` guarda a última versão válida de cada mês de empenho e pagamento, o último arquivo de
  contratos, a classificação e os manifestos. Um arquivo só entra no acervo depois que a atualização
  inteira der certo, e a versão anterior fica até o fim.
- R10: O acervo começa com uma cópia dos arquivos já baixados, com o hash conferido. Os originais ficam.
- R11: THE SYSTEM SHALL manter as duas últimas execuções concluídas. As mais antigas são listadas, e só
  apagadas com confirmação.
- R12: Os arquivos baixados não vão para o servidor.

### Download
- R13: THE SYSTEM SHALL fazer um pedido por vez, com pausa depois de cada resposta. IF a fonte responder
  401, 403, 429 ou 444, ou pedir verificação humana, THEN tudo para, sem nova tentativa. Falha de rede e
  5xx são tentadas até três vezes, com espera crescente.
- R14: Contratos: THE SYSTEM SHALL pedir as duas origens, com início de 01/01/2013 até 31/12 do segundo ano
  seguinte.
- R15: Empenhos e pagamentos: de abril a dezembro, o ano corrente até o mês atual. De janeiro a março,
  também o ano anterior inteiro. Depois de março, o ano anterior fica fechado e só é recarregado a pedido.
- R16: Entre o encerramento contábil, perto de 20/12, e meados de janeiro, o comando avisa e não segue sem
  confirmação. A primeira carga do ano é no fim de janeiro.
- R17: Classificação: só contratos novos e os que estão sem código, com as regras da spec 056.
- R18: WHERE a pessoa informar um CSV de contratos, THE SYSTEM SHALL usá-lo no lugar do download e perguntar
  a data do download e o período pedido.
- R19: IF a execução for retomada, THEN os arquivos já validados não são baixados de novo.
- R20: IF faltar coluna obrigatória, o formato for desconhecido ou uma linha não puder ser lida, THEN nada
  é gravado. Coluna nova não impede, mas aparece no topo do resumo.

### Data de cada sistema
- R21: A data de um sistema avança só quando o período pedido inclui o ano corrente até o dia do download
  **e** a resposta trouxe registros dele. Não é preciso haver contrato assinado no ano corrente.
- R22: IF um sistema vier vazio no período inteiro, THEN a data dele não avança e o que existe fica.
- R23: Arquivo só de anos anteriores atualiza os contratos, mas não avança a data.
- R24: A data registrada é a do download, e não a da gravação.
- R25: Contrato com assinatura posterior à data do download fica fora das somas até a data alcançá-la. O
  resumo mostra quantos são e quanto somam.
- R26: Um registro nunca é apagado por não ter vindo no arquivo.

### Valor original
- R27: THE SYSTEM SHALL tratar o valor original como fixo. Aditivo e alteração mudam só o valor atualizado.
- R28: A cada carga, THE SYSTEM SHALL comparar com a anterior o valor original, a data de assinatura, o fim
  original e a data de inclusão de cada contrato, pela chave número + unidade gestora + gestão.
- R29: IF o valor original mudou, THEN THE SYSTEM SHALL manter o anterior no valor na assinatura e pôr o
  contrato na lista para conferir na ficha oficial. A troca nunca é aceita sozinha.
- R30: THE SYSTEM SHALL calcular o valor na assinatura pela ficha e aceitá-lo só quando uma destas contas for
  igual, no centavo, ao atualizado menos a soma de todas as alterações:
  1. original publicado menos **todas** as alterações feitas até a data de inclusão;
  2. se a primeira não fechar, original publicado menos todas as alterações positivas.

  Nenhuma outra data é tentada para fazer a conta fechar. Só entram alterações aplicadas.
- R30a: WHERE as alterações puderem ser parcelas já previstas na assinatura, a conta da R30 não basta:
  - com o documento do contrato no portal, ele decide, pelo valor total e pela vigência;
  - sem o documento, o valor só é aceito se a ficha descrever a alteração como prorrogação ou renovação;
  - IF restar dúvida, THEN o valor não é trocado, e o contrato fica na lista.
- R30b: Há essa dúvida quando a vigência, do início ao fim, passa de 13 meses e ocorre um destes casos: os
  lançamentos de uma mesma data, somados com sinal, passam de 50% do valor calculado, sem limite máximo; ou
  um aumento de pelo menos 25% do calculado se repete de um ano para outro com valor próximo. A vigência não
  se conta da data de assinatura, e o fim original publicado não serve de prova. Lançamento errado ou em
  dobro, desfeito depois por uma redução igual ou quase igual, não é parcela: uma pessoa confere cada caso e
  registra a conclusão.
- R30c: O comando abre sozinho as fichas de quem trocou o valor original, um pedido por vez, e traz a conta e os
  documentos disponíveis no resumo. A leitura do documento é de uma pessoa, e a aceitação depende do "sim".
- R31: IF nenhuma conta fechar, ou a ficha não abrir, THEN o contrato continua na lista com o valor
  anterior. Quem está na lista não impede a atualização.
- R32: Uma carga nova não desfaz correção já feita, mesmo que a fonte mude o original, o atual ou a situação.
  A correção continua valendo, e o contrato entra na lista "reconferir". Só uma nova conferência a troca.
- R33: O valor publicado pela fonte fica guardado como veio. O valor mantido, o motivo e a data ficam em
  tabela própria, com o histórico de cada troca.
- R34: IF só a data de assinatura, o fim original ou a data de inclusão mudar, THEN o dado novo entra, e o
  resumo mostra quantos mudaram. O anterior fica no histórico (R33). Mudança de ano da assinatura aparece à
  parte, porque muda a soma dos anos.
- R35: IF o mesmo número e unidade gestora vier com outra gestão, THEN o registro anterior não é
  sobrescrito e o caso aparece no resumo. O índice atual, sem a gestão, trocaria um pelo outro.
- R36: O resumo mostra quantos contratos mudaram o valor original e a diferença em reais: a total e a que
  entraria nas somas do site.

### Resumo
- R37: O resumo sai da cópia local, depois de `dbt run` e `dbt test` sem falha, e é salvo na pasta.
- R38: No topo: ano fechado que mudou, sistema vazio ou com bem menos registros, total que caiu, valor
  original trocado e coluna nova, ausente ou com outro formato.
- R39: O corpo mostra:
  - contratos novos, alterados e que não vieram, por sistema;
  - valores originais trocados (R36) e correções a reconferir;
  - soma por ano, antes e depois, e o que muda na página inicial;
  - empenhado e pago por mês recarregado, com a diferença;
  - contratos que entram e saem da conferência, com o motivo;
  - **contratos que mudam de regra por causa de um registro vizinho**, sem mudança própria na fonte;
  - contratos sem código e códigos sem ramo;
  - documentos sem ligação, em quantidade e valor;
  - até que data vai cada sistema e o que falta.

### Gravação e troca
- R40: Antes de gravar, THE SYSTEM SHALL fazer o backup do banco, conferir o hash e restaurá-lo na estação.
  Se a restauração não for igual, para. O banco temporário fica no servidor da estação, nunca no de destino.
- R40b: A estação e o destino têm conexões próprias. THE SYSTEM SHALL comparar os servidores pelo identificador,
  e não pelo nome: com um túnel, a produção também atende em `localhost`. Se forem o mesmo, ou na dúvida, para
  sem gravar.
- R40c: Antes de gravar na cópia de trabalho, THE SYSTEM SHALL confirmar que ela é igual à origem.
- R40a: Antes de gravar, THE SYSTEM SHALL conferir o espaço livre no disco do banco, no do backup e no da
  estação. IF não houver pelo menos o dobro do que a montagem e o backup vão ocupar, THEN para sem gravar.
  O disco de outro servidor é medido por um comando configurável; sem ele, a pessoa confirma.
- R41: THE SYSTEM SHALL gravar contratos, depois classificação, depois documentos, e rodar o dbt uma vez só.
- R42: O dbt monta as tabelas em esquemas novos, ao lado dos atuais. A troca só acontece se `dbt test` passar
  e os números forem iguais aos do resumo. Até lá, o site segue com os dados anteriores completos.
- R43: A troca dos esquemas e das permissões da API é uma transação só, com limite de espera. Se não
  conseguir a trava, desiste sem mudar nada. Em produção o papel de leitura é obrigatório, e a transação só
  termina se ele ler todas as tabelas de `marts`.
- R44: IF algo falhar antes da troca, THEN o site não muda e as tabelas brutas voltam ao que eram. IF falhar
  depois, THEN o comando oferece a volta (R46). Voltar inclui remover as tabelas que a gravação criou.
- R45: Depois da troca, THE SYSTEM SHALL conferir o site público, um pedido por vez, com 2 segundos de pausa.
  Se os números divergirem, pergunta de novo uma vez por minuto, por até 12 minutos: a página inicial guarda por
  5 minutos uma data que já podia estar guardada havia quase 5, e a resposta vale mais 1 minuto pelo Cache-Control.
  Só aprova depois de 3 respostas certas seguidas, com 20 segundos entre elas e dentro dos mesmos 12 minutos. Uma
  resposta antiga zera a contagem, porque cada cópia da API tem a própria memória.
  IF a espera acabar e eles ainda divergirem, THEN a mensagem orienta primeiro a repetir o mesmo `aplicar`, que só
  confere o site de novo, e só depois o `desfazer`. Se o site recusar o pedido (403, 429 ou 444), para na hora.

### Desfazer
- R46: THE SYSTEM SHALL ter um comando que volta a última atualização inteira: esquemas, tabelas brutas,
  datas dos sistemas e acervo. As tabelas anteriores ficam no banco até a atualização seguinte dar certo.
- R47: Se as tabelas anteriores não existirem mais, a volta é pelo backup.

### Virada de ano
- R48: Até a primeira carga do ano, o site continua no ano anterior, com a data dos dados. Não aparece ano
  vazio.
- R49: Bens e serviços e obras são contados cada um até a sua própria data (data do download, vinda do banco).
  A comparação com o ano anterior usa, para cada sistema, o mesmo período do ano anterior. O site mostra as
  duas datas no rodapé, no topo da página inicial, na explicação do corte, na página do ano e na metodologia.
  Páginas de ramo, parcela por ano, lista "Terminam em breve" e CSV seguem a mesma regra.
- R50: A página inicial muda de ano quando os dois sistemas tiverem dados do ano novo. Antes disso, a página
  do ano novo mostra só o sistema que já tem dados e diz qual falta.
- R51: IF um sistema continuar sem dados do ano novo depois de 31 de março, THEN a página inicial muda de ano
  com o outro sistema, com aviso do que falta. A regra vale para os dois sistemas.

### Integração com regras das specs 058 a 065
- R52: Todas as listas conferidas versionadas no dbt (fichas, conferências, exceções de valor, renovação com
  valor total, recadastros conferidos e unidades sucessoras) continuam valendo após nova carga, mesmo que
  mudem original, atualizado, situação ou fim. Contrato listado que mudar na fonte vai para "reconferir",
  com valor antes e depois. Número novo para contrato já listado é mostrado sem aplicação automática.
  Conferências novas aceitas no resumo vão para a tabela própria (R33), com motivo, fonte e data, sem exigir
  mudança de código, e entram no backup e na volta; entre a lista versionada e a tabela, vale a mais recente.
- R53: Regras automáticas de unidade sucessora (spec 062) e recadastro na mesma unidade (spec 064) rodam em
  toda carga. O resumo mostra quem entrou ou saiu da soma por cada regra (com o motivo exibido em "Fora da
  soma"), um por um os casos de R$ 1 milhão ou mais e o total dos demais, casos de renovação com valor total
  (nunca corrigidos sozinhos, mostrando publicado, valor do período pela ficha e documentos disponíveis) e os
  casos de `duvida` do maior para o menor valor.
- R54: A cada carga, o comando procura pares candidatos de unidades sucessoras ainda fora da lista (unidade
  nova, contrato antigo em unidade nova, unidade que parou de assinar), sem consulta externa. Com 3 ou mais
  contratos em comum, pergunta sim/não/depois e guarda a resposta (um "não" não volta a perguntar); com 1 ou
  2, apenas informa.
- R55: O aviso de cadastro tardio passa do gerador estático em Go para cálculo no dbt em toda carga,
  preservando as exceções confirmadas por documento e removendo o gerador antigo. Quando a vigência publicada
  começar mais de 12 meses após a assinatura, o texto informa que o registro traz a data da assinatura do
  contrato original e o período iniciado naquela data, contando no ano da assinatura.
- R56: Destaques da página inicial só aparecem depois de conferidos. Quando uma carga trocar o maior contrato,
  o maior fornecedor ou o maior aumento, o resumo indica o novo candidato e o que falta conferir; o texto e a
  fonte podem ser gravados pelo próprio comando, sem mudança de código.
- R57: Em contratos com prazo acima de 10 anos e 1 mês, o equivalente a 12 meses permanece inalterado nas
  somas, mas o cartão "Equivalente a 12 meses" fica oculto na página do contrato, com uma frase explicando na
  metodologia que eles seguem nas somas do equivalente pelo prazo publicado.

## Exemplo do resumo
Ensaio com os dados de 28/12/2026 em cópia local, sem recarregar documentos. As somas ainda usam a data única
de hoje; com a R49, cada sistema vai até a sua.

```
ATUALIZAÇÃO DE 28/12/2026                    nada foi gravado ainda

CONFIRA PRIMEIRO
  Obras (SICOP) vieram vazias. Ficam os dados de 06/12/2026.
  Ano fechado mudou: 2025, -1 contrato, -R$ 3.830,00.
  A fonte trocou o valor original de 2 contratos. O anterior foi mantido.

ATÉ QUE DIA VÃO OS DADOS
  Bens e serviços (SIGEF)   28/12/2026   antes 27/12/2026
  Obras (SICOP)             06/12/2026   sem mudança
  As somas vão até 06/12/2026. Esperam fora delas:
    63 contratos do SIGEF, R$ 162.497.991,05
    9 obras, R$ 9.617.330,25

CONTRATOS                    novos   alterados   não vieram
  SIGEF                         17          37            0
  SICOP                          0           0        todos
  Nos alterados: 13 mudaram o valor atualizado e 24 a situação.

VALOR ORIGINAL TROCADO PELA FONTE
  2 contratos, +R$ 25.353,34 no total, R$ 0,00 nas somas do site
  UG 150001  2018CT015401  mantido 267.253,24   publicado 290.812,18
             ficha: fecha em 26.098,80. Falta conferir o documento (R30a)
  UG 450001  2026CT000965  mantido 132.919,56   publicado 134.713,96
             ficha: fecha em 132.919,56, igual ao mantido
  Só a data de inclusão mudou: 1. Assinatura: 0. Fim original: 0.

SOMAS DO SITE                 antes                 depois      diferença
  2016 a 2024                              sem mudança
  2025           5.367  3.929.209.797,26   5.366  3.929.205.967,26      -3.830,00
  2026           4.433  4.789.521.215,81   4.438  4.790.622.942,66  +1.101.726,85
  Total         57.660 40.374.593.609,39  57.664 40.375.691.506,24  +1.097.896,85

REGRAS
  Saiu da soma: 1, sem execução, por mudança na fonte
  Mudaram por causa de um registro vizinho: 0
  Correções a reconferir: não medido neste ensaio

CLASSIFICAÇÃO
  Sem código: 17 contratos novos. Código sem ramo: 0

EMPENHOS E PAGAMENTOS
  Não recarregados neste ensaio

TESTES: 59 tabelas montadas, sem erro

Digite "sim" para atualizar o site:
```

## Design

### Decisões de arquitetura
| Decisão | Alternativa considerada | Motivo |
|---|---|---|
| Baixar os contratos de todos os anos sempre | Só o ano corrente | Leva 5 segundos, e contrato antigo também muda |
| Montar ao lado e trocar | Rodar o dbt sobre as tabelas em uso | Hoje o site mostra os dados novos antes de `dbt test` terminar |
| Valor mantido em tabela própria | Alterar a tabela bruta | A bruta continua igual à fonte, e a troca fica registrada |
| Correção vale até nova conferência | Vencer quando a fonte muda | Hoje uma mudança de situação desfaz a correção |
| Comparar na cópia local | Comparar em produção | O resumo existe antes de qualquer gravação |

### Onde fica cada parte
- **Este repositório:** o comando em `ingest/`, a regra do valor original, os esquemas novos e os testes no
  dbt, as duas datas na API e nas telas.
- **Repositório de infraestrutura:** a raiz das pastas, o acesso ao banco, os Jobs do dbt, o backup e a
  troca de imagem.
- O script atual de importação roda o dbt logo depois dos contratos. Ele já aceita pular essa etapa. O
  comando novo o substitui, e o script fica como reserva até a segunda atualização sem problema.

### Tempo estimado
| Etapa | Comum | Janeiro |
|---|---|---|
| Baixar contratos | menos de 1 min | menos de 1 min |
| Baixar empenhos e pagamentos | até 7,5 min | cerca de 8 min |
| Classificação dos contratos novos | 2 a 4 min | 2 a 4 min |
| Fichas de quem trocou o valor original | 3 a 5 min | 3 a 5 min |
| Cópia local, dbt e resumo | 4 min | 4 min |
| Backup e restauração | 2 min | 2 min |
| Gravar, montar, testar e trocar | 8 min | 8 min |
| Conferir o site | 1 min | 1 min |
| **Total, sem o tempo de leitura do resumo** | **cerca de 30 min** | **cerca de 32 min** |

Medidos: contratos, documentos por mês, dbt e troca. Estimados: classificação dos novos e fichas, que
dependem de quantos contratos mudarem. A média desde março foi de cerca de 70 originais trocados por mês.

### Primeira carga em produção (30/12/2026)
Só contratos, sem erro e sem precisar desfazer.

| Etapa | Tempo |
|---|---|
| Baixar e validar os contratos | 7 s |
| Preparar inteiro: gravar na cópia, 2 fichas, classificação de 5 meses, dbt e resumo | 5 min 31 s |
| dbt na cópia local, já dentro do preparar | 2 min 12 s |
| Backup e restauração de teste | 1 min 12 s |
| Gravar | 25 s |
| Montar e testar os esquemas novos | 7 min 51 s |
| Trocar | 3 s |
| Esperar e conferir o site | 3 min 10 s |
| **Aplicar inteiro** | **12 min 41 s** |

| Ano | Antes | Depois |
|---|---|---|
| 2016 a 2024 | 47.624 contratos | sem mudança |
| 2025 | 5.360 contratos, R$ 3.855.171.052,16 | 5.359 contratos, R$ 3.855.167.222,16 |
| 2026 | 4.489 contratos, R$ 4.949.409.094,23 | 4.500 contratos, R$ 4.952.904.381,86 |
| **Total** | **57.473 contratos, R$ 37.237.518.164,87** | **57.483 contratos, R$ 37.241.009.622,50** |

A produção ficou igual ao resumo em todos os anos. A quantidade de atas e o limite somado delas não mudaram.

**O que esta carga não incluiu:**
- empenhos e pagamentos, que seguem até 24/12/2026 e só voltam a ser carregados no fim de janeiro;
- obras: o SICOP veio vazio, e ficaram os dados de 06/12/2026 (R22);
- decisões sobre unidades sucessoras, fichas e destaques da página inicial. Os casos continuam em aberto.

**Corrigido depois da carga:**
- **Alarme falso em "reconferir".** `int_reconferir` comparava o valor conferido com o do site, que é nulo nas atas.
  Por isso o resumo dizia que `540091/2024CT010186` e `160085/2025CT003501` foram para zero. Agora compara com o valor
  publicado pela fonte. Se a fonte mudar uma ata conferida, o aviso aparece.
- **Conferência do site.** Logo depois de o comando aprovar o site, um pedido à página inicial ainda trouxe a data
  antiga. A causa provável é cada cópia da API ter a própria memória de 5 minutos. Agora são exigidas 3 respostas
  certas seguidas (R45).

**Melhorias anotadas, ainda não implementadas:**
- **Caracteres invisíveis no objeto.** 16 contratos ainda têm os códigos 2, 15 ou 26, que vêm assim da fonte.
- **Pares de unidades sucessoras.** Muitos pares sugeridos parecem compras conjuntas, e não a troca de uma unidade
  por outra. O critério de 3 contratos em comum precisa ser revisto.

## Casos de borda
- Original que volta ao valor mantido → sai da lista, sem mudança na soma.
- Original trocado duas vezes entre conferências → vale o primeiro mantido, e o histórico guarda as duas.
- Contrato novo que já chega com o original alterado → não há carga anterior para comparar. Entra na lista
  se a data de inclusão for bem posterior à assinatura e a ficha mostrar alterações.
- Ficha em que a conta dá zero ou negativo → não é aceita.
- Contrato em dobro cujo registro principal saiu da soma → a correção não se aplica, como hoje.
- SICOP vazio → R22: os dados de obras ficam, com a data de 06/12/2026.

## Decisões (28/12/2026)
| # | Decisão | Onde |
|---|---|---|
| 1 | A conta da ficha usa todas as alterações até a data de inclusão. Se não fechar, vale a de todas as positivas. Nenhuma outra data é tentada | R30 |
| 2 | Em contrato de vários anos, o documento decide. Sem ele, só prorrogação ou renovação descrita na ficha. Na dúvida, não troca | R30a a R30c |
| 3 | 2021CT000206: valor na assinatura de R$ 6.840.000,00, pelo documento do contrato | Correção dos antigos |
| 4 | As correções já feitas ficam | R32 |
| 5 | Cada sistema conta até a sua própria data, a partir da implementação desta spec | R49 |
| 6 | A página inicial espera o SICOP até o fim de março, e depois muda com aviso | R50 e R51 |
| 7 | O comando abre as fichas sozinho, um pedido por vez, com a aceitação no "sim" | R30c |
| 8 | As tabelas novas são montadas ao lado das atuais, depois de conferir o espaço livre | R40a e R42 |

## Fora do escopo
- Corrigir os contratos antigos com o original trocado e mudar as páginas de empresa, órgão, ano e contrato.
  Vem **antes** da implementação desta spec.
- Agendar a atualização: ela continua sendo iniciada por uma pessoa.
- Ler as obras ficha por ficha.

## Referências de código
- `ingest/cmd/ingest/main.go` e `ingest/internal/sink/postgres.go` — importação atual dos contratos.
- `ingest/internal/normalizer/types.go` — as 51 colunas, e as mensagens de erro que hoje mostram o valor.
- `dbt/models/intermediate/int_conferencia_registro.sql` — onde a correção vence hoje.
- `dbt/models/staging/stg_excecao_valor.sql` — exceções com a mesma regra de vencimento.
- `dbt/models/marts/mart_corte.sql` — a data única que hoje vale para os dois sistemas.

## Ver também
- [[039-estrategia-atualizacao-dados-portal]] — o fluxo manual que esta spec substitui.
- [[051-modelo-dados-site-novo]] — corte, valor que conta e correções.
- [[055-empenhado-e-pago-por-contrato]] — carga dos documentos. A T9 dela passa para cá.
- [[056-ramo-pela-classificacao-oficial]] — leitura da classificação.
- [[058-valor-na-assinatura]] — correção dos contratos antigos, com a mesma conta do valor original (R30) e a
  correção que persiste (R32).
