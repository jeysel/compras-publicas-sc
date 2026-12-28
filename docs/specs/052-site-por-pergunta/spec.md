# Spec 052 — Site organizado por pergunta

## Tipo
[x] Nova feature  [x] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
As 7 páginas viram 4 páginas de dados, mais Metodologia e Como foi feito, sobre as
tabelas da spec 051. A decisão está na
[ADR-003](../../adr/003-site-por-pergunta-e-sistema-visual-proprio.md).

## Requirements (EARS)

Cada item termina com o teste que o cobre. `int:` é teste de integração em
`api/internal/httpapi/integration_test.go`, `go:` é teste de unidade em
`api/internal/site`, `web:` é teste em `web/tests`, e `captura:` é conferência
visual em 390, 768 e 1280 px, nos dois temas.

### Endereços
- R1: THE SYSTEM SHALL servir `/`, `/orgaos`, `/orgaos/{slug}`, `/fornecedores`,
  `/fornecedores/{raiz}`, `/contratos`, `/contratos/{ug}/{slug}`, `/como-foi-feito` e
  `/metodologia`, cada uma com título, descrição e endereço canônico próprios.
  `{ug}` é o slug da unidade gestora. (int: `Paginas`)
- R2: WHEN um endereço antigo é pedido, THE SYSTEM SHALL responder `308` com
  `Cache-Control: max-age=3600`, direto ao destino final. (int: `Redirecionamentos`)
- R27: WHEN o navegador guardou um redirecionamento da versão anterior, THE SYSTEM
  SHALL levar o visitante a uma página, sem ciclo. (int: `RedirecionamentosGuardadosNoNavegador`)
- R3: THE SYSTEM SHALL não ter link interno para endereço que redireciona. (int: `Paginas`)
- R4: IF a página, o órgão, a empresa ou o contrato não existe, THE SYSTEM SHALL
  responder `404` com página própria e `noindex`. (int: `Paginas`)
- R5: THE SYSTEM SHALL publicar `robots.txt` e um `sitemap.xml` com as páginas fixas,
  os órgãos ativos e as empresas com 5 contratos ou mais. (int: `SitemapERobots`)

### API
- R6: THE SYSTEM SHALL ordenar valores pela coluna numérica, com desempate pela
  chave do contrato, na API nova e em `top-aditivos`, `ramos` e
  `fornecedor-por-segmento/contratos`. (int: `OrdenaDinheiroComoNumero`)
- R7: WHEN `orgaos` ou `perfil-fornecedores` recebem filtro de ano, THE SYSTEM SHALL
  somar só os contratos do período. (int: `FiltroDeAnoMudaOsTotais`)
- R8: THE SYSTEM SHALL devolver no máximo 100 linhas por página; a lista de contratos
  tem 50, com quantidade e valor do recorte inteiro. O CSV é a exceção. (int: `PaginacaoECSV`)
- R9: THE SYSTEM SHALL transmitir `contratos.csv`, `orgaos.csv` e `fornecedores.csv`
  linha a linha, com fonte e data de corte no nome do arquivo. O de contratos para em
  50 mil linhas, e a tela avisa. (int: `PaginacaoECSV`)
- R10: THE SYSTEM SHALL manter os 18 endpoints anteriores, marcados como `deprecated`.
  (int: `SaudeEOpenAPI`, `EndpointsAntigosContinuam`)
- R11: THE SYSTEM SHALL limitar `fornecedor-por-segmento/contratos` a 500 linhas por
  padrão e 5.000 no máximo. Antes o padrão e o máximo eram 150.000.
  (int: `EndpointsAntigosContinuam`)
- R12: WHILE vários pedidos iguais esperam a página inicial ou uma lista sem filtro,
  THE SYSTEM SHALL fazer uma consulta só. (medição em staging)

- R28: THE SYSTEM SHALL não mostrar o nome interno do servidor em nenhuma resposta da
  API nem no OpenAPI. (int: `SemHostInterno`)

### Contagem e destaques
- R13: THE SYSTEM SHALL somar só registros com `fl_conta_no_total` e até a data de
  corte, e dizer o motivo de cada registro que fica fora, com link quando houver
  outro registro. (int: `ForaDasSomas`)
- R14: IF o primeiro colocado de um destaque não está em `mart_conferencia`, THE SYSTEM
  SHALL esconder o destaque e gravar um aviso no log, sem promover o segundo.
  (int: `DestaqueSoComConferencia`)
- R15: WHEN o tipo é ata de registro de preço, THE SYSTEM SHALL mostrar o limite da
  ata; sem esse filtro, atas não aparecem na lista. (int: `ForaDasSomas`)

### Dado pessoal
- R16: THE SYSTEM SHALL deixar pessoa física fora de busca, ranking, página de
  fornecedor e sitemap, e mostrá-la no contrato só como "Pessoa física".
  (int: `PessoaFisicaEBusca`, `SitemapERobots`)
- R17: IF a busca tem 11 dígitos, THE SYSTEM SHALL devolver lista vazia sem consultar
  contratos, empresas ou órgãos. (int: `PessoaFisicaEBusca`)
- R18: THE SYSTEM SHALL não gravar no log o texto buscado. (int: `PessoaFisicaEBusca`)

- R26: WHEN o contrato tem `fl_texto_omitido`, THE SYSTEM SHALL mostrar só o texto fixo
  em lista, ficha, título, busca e CSV, levar à consulta geral do portal e informar na
  Metodologia quantos são. (int: `TextoOmitido`)

### Telas
- R19: THE SYSTEM SHALL gerar os títulos a partir dos dados, com frase para alta,
  queda, estabilidade (variação menor que 2%) e texto neutro de reserva. (web: `frases`)
- R20: THE SYSTEM SHALL desenhar o mapa com áreas proporcionais ao valor, somando 100%
  e sem bloco fora da borda, e pôr o nome só onde ele cabe inteiro. (web: `mapa`; captura)
- R21: THE SYSTEM SHALL marcar o ano incompleto com tracejado e com a data de corte, e
  dar os dados de cada gráfico em tabela. (captura)
- R29: WHERE o site mostrar a data dos dados, THE SYSTEM SHALL escrever a de bens e serviços
  e a de obras, dizer qual é a última carga e até quando as somas vão. IF as duas forem do
  mesmo dia, THE SYSTEM SHALL mostrar uma só. As datas vêm do banco.
  WHILE forem diferentes, a página inicial SHALL ligar o período à explicação do corte.
  (`TestTextoDasDatas`, int: `DatasDosDados`, web: `frases`)
- R22: THE SYSTEM SHALL guardar filtros, aba, ordem e página na URL. (web: `url`)
- R23: THE SYSTEM SHALL ter estados de carregamento, vazio e erro com nova tentativa,
  foco visível, alvos de toque de 44 px e nenhum estouro horizontal. (captura)
- R24: THE SYSTEM SHALL escrever valores em português, com a unidade. (web: `formato`)

### Não funcionais
- R25: THE SYSTEM SHALL responder a página inicial em até 300 ms e 40 KB, e a busca
  em até 500 ms, dentro do limite de 256 MiB. (medição em staging)

## Design
| Decisão | Alternativa considerada | Motivo |
|---------|------------------------|--------|
| Lista de contratos abre nos mais recentes | Maior valor primeiro | Contrato novo é o que muda entre uma visita e outra |
| Valor em conferência por último na ordem por valor | Misturado | O maior da lista seria um erro da fonte. A exceção é a aba "Fora da soma" ([[053-fora-da-soma]]), em que esse valor é o assunto |
| Marca "empresa pública estadual" por lista de CNPJ em `nomes.go` | Deduzir pelo nome | O nome não prova o controle do Estado |
| `/qualidade` leva a `/metodologia?origem=qualidade` | `/metodologia` | A versão anterior respondia `308` de `/metodologia` para `/qualidade` sem `Cache-Control`, e os navegadores guardaram. Com o destino direto, quem já visitou o site entrava em ciclo. O endereço canônico continua `/metodologia` |
| Respostas sem `$schema` nem `Link` | Padrão do Huma | Os dois trazem o host do pedido, que é o nome interno do servidor |
| `contratos/filtros` e `metodologia/resumo` | Repetir as opções em cada resposta | São dados que não mudam com o filtro |
| Quem para de ler o CSV perde a conexão em 90 s | Sem prazo | Cada exportação segura uma conexão com o banco |

## Casos de borda
- Contrato assinado depois do corte → aparece na lista com "Entra na soma quando os
  dois sistemas chegarem a essa data".
- Contrato com mais de um número → a ficha lista os outros registros e, quando o valor que
  entrou na soma não é o original, mostra os dois.
- Valor atual que soma várias vigências → a ficha diz de que período é cada valor, só quando as
  datas mostram a prorrogação.
- Obra → o link oficial leva à consulta geral, porque o código que abre o detalhe não
  está nas marts.

## Fora do escopo
- Mudança em marts ou em `raw.contratos`.
- Link direto da obra no portal, que depende de um campo novo em `mart_contrato`.
- Remover os endpoints antigos e as marts que só eles usam.

## Ver também
- [[051-modelo-dados-site-novo]] — tabelas que o site lê
- [[045-correcao-evolucao-anual-home]] — exemplo usado em "Como foi feito"
- [[040-paginacao-servidor-contratos-segmento]] — limite do endpoint antigo, revisto aqui
