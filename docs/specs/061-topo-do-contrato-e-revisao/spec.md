# Spec 061 — Topo do contrato e revisão geral do site

## Tipo
[ ] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Levar fornecedor, órgão e objeto para o topo da página do contrato, simplificar abas, avisos repetidos,
lista de órgãos, gráfico anual e alinhamento dos números grandes, e corrigir textos desatualizados nas
páginas do site.

Em produção desde 29/12/2026 (`7dd3c2a`). Apenas telas e textos mudaram; o banco, a API e os totais não
mudaram (57.660 contratos e R$ 37.717.739.826,28).

## Contexto
Na página do contrato, o topo mostrava apenas o número do registro; fornecedor, órgão e objeto ficavam na
ficha ao fim da página. Nas listas, o aviso de contrato posterior à data de corte repetia-se em quase todas
as linhas, as abas "Aumentos" e "Reduções" dividiam a mesma visão de mudanças de valor, órgãos sem contrato
no ano escolhido apareciam na lista principal e os números grandes ficavam desalinhados entre linhas.

## Regras que não mudam
1. Nenhuma tabela do banco, nenhum campo da API e nenhuma coluna ou valor dos CSVs é apagado, renomeado ou
   alterado.
2. Os totais do site, por ano, ramo, órgão e empresa, a manchete e os destaques não mudam: 57.660 contratos
   e R$ 37.717.739.826,28.
3. As proteções de pessoa física e de texto omitido continuam iguais em HTML, título, descrição e JSON.

## Requirements (EARS)

### Topo da página do contrato
- R1: Na página do contrato, THE SYSTEM SHALL exibir no topo, nesta ordem:
  1. o cabeçalho com o número do registro, como hoje;
  2. o fornecedor, com link para a página da empresa;
  3. `"Contratado por: "` seguido do órgão, com link para a página do órgão;
  4. o objeto em até duas linhas; se for maior, cortar no fim de uma palavra com `"…"` e mostrar o botão
     `"Ver o objeto completo"`, que expande o texto no mesmo lugar.
- R2: R1 vale para os quatro tipos de registro: contrato, autorização de fornecimento, obra e ata.
- R3: WHERE o contratado for pessoa física, THE SYSTEM SHALL exibir o texto protegido sem link e sem expor
  nome ou documento em HTML, título, descrição ou JSON. O mesmo vale para objeto omitido.
- R4: Na ficha ao fim da página, THE SYSTEM SHALL remover as linhas Objeto, Órgão e Fornecedor e manter a
  raiz do CNPJ em linha própria quando existir.
- R5: Avisos e números grandes continuam logo abaixo do topo; no celular, os números grandes seguem perto do
  topo.

### Simplificações
- R6: Na lista de contratos, THE SYSTEM SHALL reunir "Aumentos" e "Reduções" em uma aba `"Mudanças de valor"`,
  com a escolha `"Aumentos"` (padrão) ou `"Reduções"` dentro do painel. Os endereços `aba=aumentos` e
  `aba=reducoes`, os filtros, os textos de aviso, o CSV e a API não mudam.
- R7: Nas listas de contratos, WHEN houver registro assinado depois da data de corte na página, THE SYSTEM
  SHALL mostrar um aviso único acima da lista (`"Contratos assinados depois de DD/MM/AAAA ainda não entram na
  soma, porque os dados de obras param nessa data."`) e a marca curta `"ainda fora da soma"` em cada linha
  desse tipo. Outros motivos continuam na linha, e a página do contrato não muda.
- R8: Na lista de órgãos, WHEN um ano específico estiver selecionado e sem busca ativa, THE SYSTEM SHALL
  agrupar órgãos com zero contrato no ano atrás do botão de alternância existente, ajustando texto e contagem
  do botão. A busca continua encontrando todos os órgãos, e o CSV não muda.
- R9: No gráfico anual da página inicial, cada barra e cada ano SHALL levar a `/anos/AAAA`, com suporte a
  teclado e leitor de tela. O link de texto atual continua.
- R10: Os números grandes das páginas de contrato, empresa, órgão e ano SHALL alinhar em colunas entre linhas,
  no computador e no celular, sem rolagem lateral em 390 px.

### Textos
- R11: Rodapé: `"O pago está na página de cada contrato, empresa, órgão e ano."`
- R12: "Como foi feito": trocar o limite desatualizado sobre prazos por `"Alguns contratos não têm data de
  início ou de fim válida e ficam fora da contagem dos que estão em vigência."`
- R13: Concordância com valor por extenso: usar verbo no singular quando o número por extenso for menor que 2
  (`"R$ 1,4 bilhão vem"`) e no plural a partir de 2 (`"R$ 2,1 bilhões vêm"`).
- R14: Revisar páginas, Metodologia, aba de reduções e tema escuro, corrigindo contradições claras com as
  specs 058, 059 e 060 e eventuais links quebrados.

## Design

### Decisões de arquitetura
| Decisão | Alternativa considerada | Motivo |
|---|---|---|
| Agrupar órgãos com zero contrato no ano na camada de tela | Alterar `/api/v1/orgaos/lista` | Mantém todos os campos e valores da API idênticos |
| Corte do objeto em limite de caracteres no fim de palavra com botão inline | `line-clamp` só em CSS | Permite teste determinístico do corte em fim de palavra e expansão acessível no mesmo lugar |
| Grid CSS em `.numeros` com 3 colunas no desktop, 2 no tablet e 1 no celular | Flex-wrap com `max-width` | Alinha colunas entre linhas e evita estouro horizontal em 390 px |
| Link único por coluna no gráfico anual (barra + ano) fora de `role="img"` | Dois links por ano ou `role="img"` | Uma parada de teclado por ano e leitura acessível completa por leitor de tela |

### Componentes afetados
- `api/webembed/templates/layout.html`, `contrato.html`, `contratos.html`, `como-foi-feito.html`,
  `metodologia.html`
- `web/src/formato.ts`, `frases.ts`, `style.css`
- `web/src/paginas/detalhes.ts`, `contratos.ts`, `listas.ts`
- `web/src/partes/contratos.ts`, `anual.ts`, `topo-contrato.ts`
- `web/tests/` e `api/internal/httpapi/integration_test.go`

## Ver também
- [[052-site-por-pergunta]]
- [[055-empenhado-e-pago-por-contrato]]
- [[056-ramo-pela-classificacao-oficial]]
- [[059-assinado-e-pago-por-ano]]
- [[060-alteracoes-e-grafico]]
