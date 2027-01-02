# Spec 070: página do fornecedor pronta no HTML do servidor

## Tipo
[ ] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

Publicada em produção em 02/01/2027, às 13:53 (horário de Brasília), na versão `89e6b18`. Rollback: `175e40a`.

## Resumo
`/fornecedores/{raiz}` sai do servidor com todo o conteúdo, e o navegador não monta mais nada nessa
página. Nenhum valor nem regra de cálculo muda.

## Contexto
O sitemap lista 2.446 páginas de fornecedor. O HTML inicial delas trazia só o nome e uma frase fixa: 209
caracteres no `<main>`. Os números chegavam depois, por `/api/v1/fornecedores/{raiz}/resumo`.
A [spec 068](../068-estabilidade-visual-e-leitura-pelo-google/spec.md) liberou a API ao Googlebot e
deixou os números no HTML fora do escopo. Buscadores que não executam JavaScript continuavam sem ver nada.

## Requirements (EARS)

### Funcionais
- **R1.** THE SYSTEM SHALL entregar no HTML o resumo, os totais, o assinado e pago por ano, os órgãos
  compradores e os contratos recentes, com links para `/orgaos/` e `/contratos/`.
- **R2.** THE SYSTEM SHALL tirar os números da página e da API da mesma função, `Store.FornecedorResumo`.
- **R3.** WHEN o fornecedor tiver mais contratos na soma do que "Contratos recentes" mostra
  (`site.ContratosRecentes`), THE SYSTEM SHALL mostrar "Maiores contratos", com os 5 maiores pelo valor na soma.
- **R4.** IF qualquer consulta do resumo falhar, THEN THE SYSTEM SHALL responder 503 com
  `Cache-Control: no-store`, sem nenhum dado do fornecedor.
- **R5.** IF o fornecedor não existir, THEN THE SYSTEM SHALL responder 404, como antes.
- **R6.** WHEN o JavaScript da versão anterior abrir o HTML novo, THE SYSTEM SHALL manter o conteúdo intacto.
- **R7.** THE SYSTEM SHALL omitir a seção cujo dado não existe.
- **R9.** THE SYSTEM SHALL dizer na legenda de "Contratos recentes" quantos contratos a lista traz, e só
  escrever "assinados por último" quando houver mais do que ela mostra.

### Não-funcionais
- **R8.** THE SYSTEM SHALL responder a página com p95 de até 10 ms sem concorrência, na medição local.

## Design
| Decisão | Alternativa considerada | Motivo |
|---------|------------------------|--------|
| Página inteira no servidor | Só os blocos principais, com o resto pelo JavaScript | O navegador teria de inserir números e gráfico no meio do conteúdo, com risco de deslocar o layout |
| Frases e formatos escritos em Go, com os mesmos casos lidos pelos testes em Go e em Node | Só testes separados | As páginas de órgão, ramo e ano ainda usam o TypeScript, e as duas escritas não podem se afastar |
| Período do resumo tirado de `anos` | `primeiro_contrato` e `ultimo_contrato` | O último conta também registros fora das somas |
| Sem cache próprio | Guardar cada página em memória | A página leva de 1 a 2 ms. O cache atual tem 64 posições, e os fornecedores expulsariam dele a página inicial |
| `maiores_contratos` acrescentado à API | Consulta só da página | A API e o HTML mostram os mesmos contratos |

O `no-store` no 503 fica na função que escreve todas as páginas. Por isso, vale também para o 503 das
páginas de órgão, ramo, ano e contrato.

O endpoint `/api/v1/fornecedores/{raiz}/resumo` e o `robots.txt` não mudam.

### Componentes afetados
- `api/internal/site/entidades.go` e `tipos.go`: `Maiores` e as constantes dos limites.
- `api/internal/webpages/`: `fornecedor.go` (monta a página), `formato.go`, `frases.go`, rota e `no-store`.
- `api/webembed/templates/`: `fornecedor.html` e o aviso de `<noscript>`, que some quando o conteúdo já vem pronto.
- `web/src/`: sai `fornecedor()` e entra o estilo do ano como cabeçalho de linha.

## Casos de borda
- Nenhum contrato na soma: o resumo diz isso, e as seções sem dado não aparecem.
- Nome com `&`, aspas ou `<`: o `html/template` escapa.
- `mart_corte` vazia: 503 na página e 500 na API. Antes, a API respondia 404. Os endpoints de dados da API
  respondem 500 a qualquer falha de consulta, e este segue a regra.
- JavaScript antigo com HTML novo: não altera a página. Fica um erro no console, `falta o elemento #estado`.
  O caso é raro, porque os arquivos têm hash no nome.

## Medição
Local, com cópia dos dados da carga de 30/12/2026, um núcleo para a API e 300 fornecedores:

| | Antes | Depois |
|---|---|---|
| HTML, p50 / p95 | 0,2 / 0,3 ms | 1,4 / 2,3 ms |
| HTML com 20 pedidos simultâneos, p95 | 3 ms | 13 a 17 ms, sem erros |
| Lighthouse no celular | 100 em tudo, CLS 0 | 100 em tudo, CLS 0 |

No Chrome, o texto, os links e os rótulos de 220 páginas ficaram iguais aos de antes. As únicas diferenças são
o resumo, "Maiores contratos", a saída do aviso de `<noscript>` e, nas listas completas, a legenda de "Contratos recentes" (R9).

### Em produção
Nos 15 minutos seguintes à publicação, em 02/01/2027:

| | Resultado |
|---|---|
| Páginas de fornecedor, uma a cada 2 s | 448 pedidos, todos com 200 e com o resumo no HTML |
| p50 / p95 / pior p95 em um minuto | 5,9 / 11,0 / 20,3 ms |
| Respostas 5xx, reinícios e throttling de CPU | nenhum |
| Memória máxima por pod | 16,6 MiB |

Em staging, com um pod só, 300 páginas em sequência e sem pausa deram p95 de 37 a 51 ms, no limite do critério
de 50 ms: a cota de CPU do pod acaba. Com 20 pedidos simultâneos por 60 segundos, p95 de 249 ms, sem erros.

Um visitante perdeu um pedido durante a troca dos pods. A causa não é desta spec: ver a
[spec 071](../071-troca-de-versao-sem-perder-pedidos/spec.md).

## Fora do escopo
- `/orgaos/{slug}`, `/ramos/{slug}`, `/anos/{ano}` e `/contratos/{ug}/{slug}`, que continuam montadas no navegador.
- Cache na borda.

## Referências de código
- `api/internal/webpages/testdata/formato.json`: casos lidos por `formato_test.go` e `web/tests/formato-compartilhado.test.ts`.
- `api/internal/httpapi/fornecedor_integration_test.go`: R1 a R4, inclusive a falha em cada consulta.
- `api/internal/httpapi/integration_test.go`: R5.

## Ver também
- [Spec 048](../048-migracao-postgres-para-bigquery/spec.md): a base de leitura destas páginas depois da migração.
- [Spec 059](../059-assinado-e-pago-por-ano/spec.md) e [spec 060](../060-alteracoes-e-grafico/spec.md): tabela e gráfico por ano.
