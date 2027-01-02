# Spec 072: páginas de órgão, ramo e ano prontas no HTML do servidor

## Tipo
[ ] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [x] em implementação  [ ] implementado  [ ] arquivado

## Resumo
`/orgaos/{slug}`, `/ramos/{slug}` e `/anos/{ano}` saem do servidor com todo o conteúdo, como a página do
fornecedor desde a [spec 070](../070-fornecedor-pronto-no-servidor/spec.md). Nenhuma regra de cálculo muda.

## Contexto
São 190 órgãos, 21 ramos e 11 anos. O HTML inicial dessas páginas trazia só o nome e uma frase fixa, e os
números chegavam pela API. Quem não executa JavaScript não via nenhum.

Em `/orgaos/{slug}`, a legenda de "Contratos recentes" dizia sempre "Os 10 contratos assinados por último",
mesmo quando o órgão tinha menos.

## Requirements (EARS)

### Funcionais
- **R1.** THE SYSTEM SHALL entregar no HTML todas as seções que o navegador montava nas três páginas.
- **R2.** THE SYSTEM SHALL tirar os números da página e da API da mesma função: `Store.OrgaoResumo`,
  `Store.RamoPagina` e `Store.AnoResumo`.
- **R3.** THE SYSTEM SHALL abrir cada página com um resumo: o total, a quantidade de contratos, o período e até
  3 dos maiores em cada grupo, com links. No órgão, empresas e ramos; no ramo, órgãos e empresas; no ano, os três.
- **R4.** WHILE o ano do corte estiver incompleto, THE SYSTEM SHALL dizer até que data vão os dados dele.
- **R5.** THE SYSTEM SHALL ligar entre si as páginas de fornecedor, órgão, ramo e ano. Os anos da tabela por ano
  viram links.
- **R6.** THE SYSTEM SHALL dizer na legenda de "Contratos recentes" do órgão quantos contratos a lista traz, e só
  escrever "assinados por último" quando houver mais do que ela mostra.
- **R7.** IF qualquer consulta falhar, THEN THE SYSTEM SHALL responder 503 com `Cache-Control: no-store`, sem
  nenhum dado da página.
- **R8.** IF o órgão, o ramo ou o ano não existir, THEN THE SYSTEM SHALL responder 404, como antes.
- **R9.** THE SYSTEM SHALL manter endereços, título, descrição, canonical, `robots.txt` e os campos atuais da API.
- **R10.** WHEN uma carga trocar as tabelas, THE SYSTEM SHALL deixar de usar as páginas guardadas em memória.

### Não-funcionais
- **R11.** Em staging, mediana de 5 repetições do p95 em sequência de até 50 ms. Com 20 pedidos simultâneos por
  60 segundos, p95 de até 500 ms, nenhum erro, nenhum reinício e memória abaixo de 200 MiB.

## Design
| Decisão | Alternativa considerada | Motivo |
|---------|------------------------|--------|
| Guardar em memória o HTML pronto dos três tipos | Nenhum cache, ou guardar só os números | Ver "Por que o cache" |
| Cache separado, com 256 posições | O cache que já existe | Ele tem 64 posições, e 222 páginas expulsariam a inicial. Com uns 30 KB cada, não chegam a 10 MB |
| Versão da carga tirada dos arquivos das tabelas de `marts` | Só o prazo de 5 minutos | A carga troca os arquivos. O prazo continua valendo, para uma correção feita à mão |
| Data de corte presa à mesma versão | A que já está em memória | Uma página nova sairia com a data de corte antiga |
| Peças comuns em `partes.html` e `partes.go` | Repetir em cada página | As quatro páginas mostram os mesmos quadros, gráficos e listas |
| `mart_corte` vazia responde 503 | 404 | O endereço existe; o que falta é dado |

A chave do cache custa uma consulta ao catálogo do Postgres por pedido. Se ela falhar, a resposta é 503. Erro e
404 não ficam guardados, e a API não usa este cache.

### Por que o cache
Em staging, sem cache, só a API do ano levava 65 ms (p95) e a do ramo, 46. Com os números de ano e ramo em memória,
o ano passou (7,6 ms), mas o ramo ficou em 69 e o órgão, sem cache, em 52. O pod tem um quarto de núcleo: a cada 100 ms,
depois de gastar 25 ms de CPU, ele para até o período seguinte. Montar o HTML custa cerca de 1 ms, e um pedido em
cada vinte caía nessa pausa. Com o HTML guardado, cada pedido gasta 0,08 ms.

### O que muda no texto
- Entram o resumo, a nota do ano incompleto e os links nos anos.
- A frase "N contratos desde 2016, somando…", de órgão e ramo, sai: o resumo diz o mesmo com o total exato. A
  data do último contrato fica.
- A legenda de "Contratos recentes" do órgão fica certa.
- O aviso de `<noscript>` sai.

### Campos novos na API
`principais_ramos` em órgão e fornecedor; `principais_orgaos`, `principais_fornecedores` e `principais_ramos` no
ano. Nenhum campo muda nem sai.

### Componentes afetados
- `api/internal/site/`: os campos novos, `PaginaGuardada` (cache) e `corteDaPagina`.
- `api/internal/webpages/`: `orgao.go`, `ramo.go`, `ano.go`, `partes.go`, `porano.go` e `contratos.go`.
- `api/webembed/templates/`: `orgao.html`, `ramo.html`, `ano.html` e `partes.html`.
- `web/src/`: sai o código que montava as três páginas.

## Casos de borda
- Nenhum contrato na soma: o resumo diz isso, e as seções sem dado não aparecem.
- Ano em que um dos sistemas ainda não publicou: o aviso continua.
- JavaScript antigo com HTML novo: vale o que diz a spec 070.

## Medição
No Chrome, com cópia dos dados da carga de 30/12/2026, o texto, os links e os rótulos das 222 páginas ficaram
iguais aos de antes, fora o que esta spec lista em "O que muda no texto".

## Fora do escopo
- `/contratos/{ug}/{slug}`, que continua montada no navegador.
- Cache na borda.

## Referências de código
- `api/internal/httpapi/paginas_integration_test.go`: R1 a R8 e R10.
- `api/internal/webpages/testdata/formato.json`: casos lidos pelos testes em Go e em Node.

## Ver também
- [Spec 058](../058-valor-na-assinatura/spec.md), [spec 063](../063-ramos-prazos-e-forma-de-contratacao/spec.md) e
  [spec 065](../065-valor-por-ano-do-prazo/spec.md): as contas que estas páginas mostram.
