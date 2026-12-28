# Spec 056 — Ramo pela classificação oficial

## Tipo
[x] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

Em produção desde 28/12/2026, com os códigos de 78.370 contratos. A soma dos 21 ramos é igual ao total
do site: 57.660 contratos e R$ 40.374.593.609,39.

## Resumo
Usar a classificação que o Estado dá a cada contrato para definir o ramo de atividade, e deixar o
texto do contrato para os casos em que ela é ampla ou falta.

## Contexto
Hoje o ramo sai só do texto. Alguns contratos ficam no ramo errado por causa de uma palavra solta:

| Contrato | Ramo hoje | Classificação oficial |
|---|---|---|
| 2018CT015481 | Educação e capacitação | 161, Prestação de Serviços Terceirizados |
| 2020CT001460 | Licenças de software | 161, Prestação de Serviços Terceirizados |
| 2023CT001225 | Licenças de software | 161, Prestação de Serviços Terceirizados |
| 2022CT000693 | Material de escritório e equipamentos | 192, Serviços de Gráfica |

A classificação está na lista de contratos do Portal da Transparência, com 25 contratos por página.
Ela não está no CSV do portal, no CSV dos Dados Abertos nem no dicionário de dados. Em 28/12/2026,
16 páginas sorteadas trouxeram 400 contratos, todos com código, e 394 estavam na base. A lista
informou 78.373 contratos do SIGEF desde 2016.

## Requirements (EARS)

### Leitura
- R1: THE SYSTEM SHALL ler a lista por mês, com um pedido por vez e pelo menos 2 segundos de pausa
  depois de cada resposta. Nunca roda junto com outra leitura do mesmo portal.
- R2: IF a fonte responder 401, 403, 429, 444 ou outro 4xx, redirecionar ou pedir verificação humana,
  THEN THE SYSTEM SHALL parar tudo, sem tentar de novo.
- R3: IF houver falha de rede ou 5xx, THEN THE SYSTEM SHALL tentar o pedido até três vezes, com espera
  crescente, e depois parar.
- R4: WHEN um mês terminar, THE SYSTEM SHALL comparar os contratos únicos com o total informado. Se não
  bater, relê o mês, até três leituras. Se ainda não bater, lê o mês por semanas (R4a).
- R4a: WHERE a leitura por semanas trouxer todas as linhas informadas e todos os contratos da
  leitura do mês, THE SYSTEM SHALL aceitar o mês se cada repetição vier na mesma página e com o
  mesmo código, e registrar o contrato repetido. IF a repetição tiver dois códigos, ou vier em
  páginas ou semanas diferentes, THEN o mês fica pendente e sem arquivo.
- R5: WHEN a leitura recomeçar, THE SYSTEM SHALL pular os meses prontos.
- R6: THE SYSTEM SHALL guardar só unidade gestora, gestão, número, código e data da leitura. O resto da
  resposta é descartado em memória, sem ir para arquivo, log nem mensagem de erro.
- R7: IF a resposta vier em outro formato, THEN THE SYSTEM SHALL parar sem gravar o mês.
- R8: Os nomes dos códigos são pedidos uma única vez, no fim. Código sem nome não vira ramo por
  dedução: vai para revisão.

### Regra do ramo
- R9: WHERE o código for específico, THE SYSTEM SHALL usar o ramo da tabela de códigos.
- R10: WHERE o código for amplo, THE SYSTEM SHALL usar o ramo do texto só quando ele estiver na lista de
  ramos aceitos daquele código. Se o texto indicar outro ramo, ou nenhum, vale o ramo da tabela de
  códigos. Assim, uma palavra solta não leva um contrato do 161 para "Licenças de software".
- R11: IF o contrato não tiver código, ou o código não estiver na tabela, THEN THE SYSTEM SHALL usar o
  texto.
- R12: No texto, o resumo que já define o ramo prevalece sobre uma palavra solta do objeto. Uniforme
  escolar, ou para alunos e escolas, é "Educação e capacitação"; os demais são "Segurança pública".
- R12a: WHERE o código não descrever o objeto, THE SYSTEM SHALL corrigir o ramo pelo texto, só nestes
  casos (macro `ajuste_de_ramo`):
  - 161 com limpeza ou servente e dois ou mais outros postos: "Serviços terceirizados". Só limpeza
    continua em "Limpeza e higiene";
  - 161 aceita "Agropecuária" só em serviço veterinário; não aceita "Meio ambiente e recursos hídricos"
    em ar-condicionado e limpeza urbana, nem "Manutenção e suporte de software" em conserto de equipamento;
  - 180 com serviço funerário e 164 com hospedagem sem refeição: "Outros";
  - 255 com gás liquefeito, GLP ou gás de cozinha: "Combustíveis e energia";
  - sustentação, evolução ou suporte de um sistema: "Manutenção e suporte de software". Não vale para
    compra de equipamento, licença ou desenvolvimento.
- R13: THE SYSTEM SHALL criar os ramos "Serviços terceirizados" e "Serviços bancários e financeiros".
- R14: Obras do SICOP seguem em "Obras e construção".
- R15: THE SYSTEM SHALL guardar e mostrar na ficha a origem do ramo de cada contrato: classificação
  oficial, classificação oficial e texto, só o texto, ou sistema de obras.
- R15a: THE SYSTEM SHALL manter os endereços e filtros de ramo que já existiam, e trazer o código e o
  nome da classificação oficial no fim do CSV de contratos.
- R16: A soma dos ramos é igual ao total do site.

Ramo esperado dos quatro contratos do contexto, que viram casos de teste:

| Contrato | Código | Ramo esperado |
|---|---|---|
| 2018CT015481 | 161 | Serviços terceirizados |
| 2020CT001460 | 161 | Serviços terceirizados |
| 2023CT001225 | 161 | Serviços terceirizados |
| 2022CT000693 | 192 | Outros |

### Cargas seguintes
- R17: IF a leitura falhar, THEN a carga de contratos segue com os códigos já guardados.
- R18: THE SYSTEM SHALL guardar os códigos em tabela própria. `raw.contratos` não muda.

### Medição
- R19: THE SYSTEM SHALL medir o acerto em dois grupos separados: 200 contratos sorteados e os 100
  maiores. Os 100 maiores são divididos em 64 com a ficha oficial já lida e 36 inéditos. Os 200
  sorteados e os 36 inéditos não são usados para criar nem ajustar regra. Os 64 já serviram para
  conhecer nomes de códigos e comparar códigos com ramos, e por isso o acerto deles é publicado à
  parte.
- R20: Na Metodologia, THE SYSTEM SHALL dizer, em texto simples, que a amostra sorteada foi lida por um
  agente de IA e o resultado aproximado, e o que é oficial e o que é automático. Os números por grupo
  ficam nesta spec.

## Design

### Decisões de arquitetura
| Decisão | Alternativa considerada | Motivo |
|---|---|---|
| Subcomando `ingest ler-classificacao` | script avulso | mesmos testes e mesma imagem da carga |
| Um CSV por mês, gravado só depois de conferido | gravar direto no banco | recomeçar é ver que arquivos existem, e a leitura não depende do banco |
| Endereço da fonte passado como argumento | endereço fixo no código | o endereço pode mudar sem nova versão |
| Uma tabela para o código de cada contrato (`raw.contratos_classificacao`) e outra para código e ramo (`stg_classificacao_ramo`) | coluna em `raw.contratos` | a carga de contratos não muda, e a revisão de um ramo é uma mudança de código |
| Carga que só acrescenta ou atualiza | trocar a tabela inteira | uma leitura parcial não apaga código já guardado |
| Pausa mínima de 2 segundos sem opção para diminuir | pausa livre | evita engano na linha de comando |

### Amostra da medição
Foi escolhida em 28/12/2026, antes de qualquer regra nova, entre os contratos do SIGEF que contam na
soma. Obras do SICOP ficam fora, porque o ramo delas não depende de texto nem de código. Também ficam
fora os quatro contratos do contexto, que motivaram a mudança. O sorteio não inclui os 100 maiores.

A lista está guardada fora do repositório e será publicada com o resultado. O SHA-256 dela é
`113f9f16e09f95765918c2e9278e5171f7ec1eec76ae590896367ee0550376d6`.

Dos 100 maiores, 64 já tiveram a ficha oficial lida em conferências anteriores, e um dos sorteados
também. Os nomes de código do rascunho vieram das fichas lidas, e elas foram usadas para comparar
códigos com ramos.

### Resultado da medição
Julgamento feito por um agente de IA, sobre o texto dos contratos, em 28/12/2026, **antes** das correções
da R12a:

| Grupo | No ramo certo | Total |
|---|---:|---:|
| Sorteados | 186 | 200 |
| Maiores inéditos | 33 | 36 |
| Maiores com ficha já lida | 63 | 64 |

Outros 13 sorteados são discutíveis. As correções da R12a saíram desta leitura. Por isso a amostra não
serve para medir de novo, e não há acerto calculado depois delas. Uma medida nova precisa de outra
amostra.

### Conferência das correções
Os contratos que mudaram foram listados por correção, e os de R$ 5 milhões ou mais foram lidos um a um.
A primeira versão levava ar-condicionado para "Meio ambiente e recursos hídricos" e notebook para
"Manutenção e suporte de software". As duas falhas foram corrigidas e viraram casos de teste.

## Casos de borda
- Mês sem contrato: arquivo só com o cabeçalho.
- Total que muda durante a leitura, ou contrato com dois códigos: o mês é relido.
- Contrato com dois contratados: a fonte repete a linha, com o mesmo código. Aceito como exceção
  registrada (R4a).
- Contrato em mais de um mês: o filtro pegaria contratos vigentes, e não os iniciados no mês. O piloto
  de dois meses confere isso antes de seguir.
- Contrato novo entre a leitura e a carga: fica sem código e usa o texto até a leitura seguinte.

## Limites conhecidos
- A classificação é escolhida por quem cadastra o contrato, e pode não descrever bem o objeto.
- Há códigos amplos. "Serviços de Manutenção em Geral", por exemplo, inclui capina e exames.
- O portal só dá o código na lista. O nome aparece na ficha de cada contrato.

## Fora do escopo
- Agendar a leitura.
- Classificar obras do SICOP em ramos menores.

## Referências de código
- `ingest/internal/classificacao/` — leitor e testes
- `ingest/cmd/ingest/classificacao.go` — subcomando
- `ingest/internal/classificacao/pasta.go` e `ingest/internal/sink/classificacao.go` — carga dos códigos
- `dbt/models/staging/stg_classificacao_ramo.sql` — ramo de cada código
- `dbt/models/intermediate/int_contratos_ramo.sql` — regra do ramo e origem
- `dbt/macros/classificar_ramo.sql` — regra do texto

## Ver também
- [[051-modelo-dados-site-novo]] — ramo de atividade pelo texto
- [[055-empenhado-e-pago-por-contrato]] — outra leitura do mesmo portal
