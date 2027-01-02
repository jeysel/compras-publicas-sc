# Spec 068: estabilidade visual, leitura pelo Google e cache

## Tipo
[ ] Nova feature  [x] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

Publicada em produção em 01/01/2027, na versão `2b10a3f`. Rollback: `f061d6c`.

## Resumo
A página para de andar quando os dados chegam, o Google passa a ver os números e os arquivos sem
hash no nome ganham cache. Nenhum valor, regra de cálculo ou texto de ressalva muda.

## Contexto
Medição no PageSpeed em 01/01/2027, na versão `f061d6c`. CLS é a medida de quanto a página se move
sozinha enquanto carrega; até 0,1 é considerado bom.

| Página | Nota celular | CLS celular | Nota computador | CLS computador |
|---|---|---|---|---|
| `/` | 92 | 0,171 | 82 | 0,383 |
| `/orgaos` | 98 | 0,095 | 82 | 0,364 |
| `/fornecedores` | 94 | 0,157 | 78 | 0,564 |
| `/ramos` | 96 | 0,127 | 84 | 0,317 |
| `/contratos` | 90 | 0,209 | 90 | 0,207 |
| `/metodologia` | 100 | 0 | 100 | 0,005 |
| `/orgaos/{slug}` | 80 | 0,475 | 76 | 1,027 |
| `/fornecedores/{raiz}` | 80 | 0,474 | 76 | 0,961 |
| `/ramos/{slug}` | 78 | 0,575 | 76 | 1,028 |
| `/contratos/{ug}/{slug}` | 77 | 0,630 | 76 | 0,844 |
| `/anos/{ano}` | 83 | 0,336 | 76 | 1,028 |

### Causa do CLS
O conteúdo que chega da API empurra o rodapé (na inicial, a `.faixa-processo`) para fora da tela. No
computador, a barra de rolagem aparece no mesmo instante e desloca a página inteira 7 px. O navegador
multiplica a área total pelo maior movimento, e o CLS passa de 1. Nas listas e na inicial, os textos do
topo também ganham linhas e empurram os filtros e o mapa.

### Causa da leitura pelo Google
A Inspeção de URL do Search Console mostra a inicial indexada sem nenhum número, com
`/api/v1/home/resumo` "bloqueado pelo robots.txt". O `robots.txt` bloqueava todo o `/api/`.

## Requirements (EARS)

### Funcionais
- **R1.** WHEN os dados chegarem, THE SYSTEM SHALL manter no lugar o que já estava visível, com CLS de
  até 0,1 em todas as páginas da tabela, no celular e no computador.
- **R2.** IF a API falhar ou a lista vier vazia, THEN THE SYSTEM SHALL mostrar o aviso sem esqueleto,
  sem "Carregando" e sem `aria-busy`.
- **R3.** WHILE uma lista espera resposta, THE SYSTEM SHALL marcar `#lista` com `aria-busy="true"`. Um
  pedido cancelado por outro mais novo não retira a marca.
- **R4.** THE SYSTEM SHALL permitir ao Googlebot os endpoints que as páginas usam e manter bloqueado o
  resto de `/api/`: os CSV, a busca e a lista de contratos com filtro.
- **R5.** THE SYSTEM SHALL responder `X-Robots-Tag: noindex` em todo `/api/`, também nos erros.
- **R6.** THE SYSTEM SHALL dar aos links seguidos tamanho ou distância de 24 px.
- **R7.** WHEN uma faixa do mapa tiver menos de 24 px de altura, THE SYSTEM SHALL mostrá-la só como
  desenho e oferecer o mesmo link na frase acima do mapa.

### Não-funcionais
- **R8.** THE SYSTEM SHALL servir os arquivos de `/static/` fora de `/static/assets/` com
  `Cache-Control: public, max-age=86400` e `ETag`, e responder 304 a um `If-None-Match` que confira.
  Arquivo inexistente não sai com esse cache.
- **R9.** O CI SHALL falhar se houver código Go sem `gofmt` ou reprovado pelo `go vet`.

## Design
### Decisões
| Decisão | Alternativa considerada | Motivo |
|---------|------------------------|--------|
| `main` com `min-height: 100vh` nas páginas que montam dados | Esqueleto com a altura final de cada página | O rodapé já nasce fora da tela, com a barra de rolagem presente, sem prever a altura de cada página |
| Molde invisível (`.reserva`, com o texto em `data-reserva`) | Altura fixa por largura de tela | Guarda o número certo de linhas em qualquer largura. O texto mais curto deixa uma folga abaixo dele |
| `#datas` da Metodologia pronto no servidor | Molde, como nos outros | O texto já era calculado para o rodapé |
| `Allow` por endpoint no `robots.txt` | Retirar o `Disallow` | O Google usa a regra de caminho mais longo; os CSV, a busca e as combinações de filtro continuam fora do rastreamento |
| `noindex` por cabeçalho em `/api/` | Só o `robots.txt` | O `robots.txt` controla a leitura, não a indexação: liberado, o JSON poderia virar resultado de busca |
| `ETag` com SHA-256, calculado na subida, e comparação pelo `http.ServeContent` | `immutable`; comparador próprio | O nome não tem hash, então o conteúdo pode mudar. O `ServeContent` já trata forma fraca, lista e `*` |
| Coluna do ano com no mínimo 188 px em `.filtros-linha` | Deixar como estava | Em 768 px, "2026 (incompleto)" saía cortado |

### Componentes afetados
- `web/src/style.css`: altura mínima, `.reserva`, distância dos links seguidos e coluna do ano.
- `web/src/partes/mapa.ts`: faixa fina sem link e link na frase.
- `web/src/partes/estados.ts`: `ocupar`, usado nas quatro listas.
- `web/src/paginas/inicio.ts`: a caixa de `#prazo-longo` some quando não há texto ou a API falha.
- `api/webembed/templates/`: moldes e `#datas`.
- `api/internal/webpages/rotas.go`: `robots.txt`.
- `api/internal/httpapi/server.go`: `noindex`, cache e `ETag`.
- `.github/workflows/build-and-push.yml`: `gofmt` e `go vet`.
- `scripts/validar-producao.sh`: conferência do site publicado.

## Casos de borda
- API fora do ar: aviso e botão "Tentar de novo"; ao voltar, a página se monta inteira.
- Faixa que passa de 24 px ao mudar a largura da janela: o link volta.
- Texto mais longo que o molde: a linha a mais ainda empurra o que vem abaixo, mas pouco.

## Medição
Chrome, com a API atrasada e a barra de rolagem visível, sobre uma cópia local dos dados, em 412, 768
e 1350 px: CLS de 0 a 0,006 nas onze páginas da tabela.

## Fora do escopo
- **Cache na borda.** A nota não depende disso, e a atualização mensal confere o site por até 12
  minutos. Um cache maior faria essa conferência falhar ou mostrar dado velho.
- **Números no HTML pelo servidor.** Só se o Google continuar sem ver os dados depois do `Allow`.
  Exigiria repetir em Go as frases que hoje estão em `frases.ts`. A página do fornecedor passou a sair
  pronta na [spec 070](../070-fornecedor-pronto-no-servidor/spec.md); as outras continuam assim.
- **`/contratos?aba=aumentos` no computador.** O CLS local ainda é 0,276 (antes, até 0,653), porque a
  aba só é escolhida depois da primeira pintura. O endereço canônico não tem isso.
- CSP e reflow do mapa.

## Referências de código
- `web/tests/estabilidade.test.ts` e `web/tests/ajustes-de-uso.test.ts`: R2, R3 e R7.
- `api/internal/httpapi/server_test.go` e `integration_test.go`: R4, R5 e R8.

## Ver também
- [Spec 069](../069-erro-de-arquivo-fora-do-cache/spec.md): o 404 do CSS que a borda guardou nesta publicação.
- [Spec 027](../027-cache-busting-vite-static/spec.md): cache dos arquivos com hash no nome.
- [Spec 052](../052-site-por-pergunta/spec.md): páginas, `robots.txt` e sitemap.
- [Spec 066](../066-ajustes-de-uso/spec.md): faixas do mapa como links.
