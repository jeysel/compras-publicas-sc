# Tasks — Spec 061

## T1. Topo da página do contrato
- [x] Adicionar `#resumo-topo` em `api/webembed/templates/contrato.html`.
- [x] Criar `web/src/partes/topo-contrato.ts` com corte de objeto no fim de palavra (`"…"`) e botão `"Ver o objeto completo"`, fornecedor (com link só para empresa; texto protegido sem link para pessoa física) e `"Contratado por: "` com link para o órgão.
- [x] Atualizar `contrato()` em `web/src/paginas/detalhes.ts` para preencher o topo e remover Objeto, Órgão e Fornecedor da ficha, mantendo `CNPJ (raiz)` em linha própria.
- [x] Ajustar estilos de `.contrato-topo` no computador e no celular (390 px, números grandes perto do topo).

## T2. Simplificações nas telas
- [x] Unir Aumentos e Reduções na aba `"Mudanças de valor"` em `contratos.html` e `web/src/paginas/contratos.ts`, mantendo `aba=aumentos` (padrão) e `aba=reducoes`, filtros, avisos, CSV e API.
- [x] Mostrar aviso único acima das listas de contratos quando houver registro posterior à data de corte na página e marca curta `"ainda fora da soma"` nas linhas correspondentes (`web/src/partes/contratos.ts`, `contratos.ts`, `detalhes.ts`).
- [x] Na lista de órgãos (`web/src/paginas/listas.ts`), esconder órgãos com zero contrato no ano escolhido junto dos sem contratos recentes atrás do botão, ajustando texto e contagem; busca continua encontrando todos e CSV não muda.
- [x] Tornar cada barra e cada ano do gráfico anual (`web/src/partes/anual.ts`) link acessível para `/anos/AAAA`, mantendo o link de texto atual.
- [x] Alinhar `.numeros` em grid responsivo em `web/src/style.css` (computador e celular, sem rolagem lateral em 390 px).

## T3. Textos e revisão geral
- [x] Atualizar rodapé em `layout.html` e limite de prazos em `como-foi-feito.html`.
- [x] Corrigir concordância de verbo com valor por extenso (`valorPlural` em `formato.ts`, `prazoLongo` em `frases.ts`).
- [x] Revisar textos da Metodologia e demais páginas contra specs 058, 059 e 060 e tema escuro.

## T4. Testes e validação
- [x] Testes em `web/tests/`: objeto curto, longo, vazio e omitido; empresa e pessoa física; os quatro tipos de registro; endereços antigos das abas (`aba=aumentos`, `aba=reducoes`); lista com e sem contrato depois do corte; verbo no singular e no plural; lista de órgãos no ano escolhido.
- [x] Teste de integração em `api/internal/httpapi/integration_test.go` garantindo que nome e objeto protegidos de pessoa física não aparecem no topo, no título, na descrição nem no JSON.
- [x] Conferir build do frontend, testes do site, testes da API, ausência de rolagem lateral em 390 px e integridade dos totais e da API.
