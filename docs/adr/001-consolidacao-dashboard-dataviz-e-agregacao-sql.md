# ADR-001: Consolidação do Painel (13 → 7 páginas), Melhorias de DataViz e Agregação SQL Server-Side

**Status:** Implementado  
**Data:** 2026-12-06  
**Escopo:** `api/`, `web/`, `README.md`

---

## Contexto

Com a evolução incremental do painel ao longo das specs 012–038, a navegação atingiu 13 páginas distribuídas em dois dropdowns artificiais (*Gráficos* e *Relatórios*), gerando três problemas de produto e engenharia:

1. **Fragmentação de domínio:** o mesmo assunto aparecia em dois lugares separados (por exemplo, *Fornecedor por segmento* existia simultaneamente em `/graficos/fornecedor-por-segmento` e `/relatorios/fornecedor-por-segmento`), além de uma página oculta (`/relatorios/variacao-prazo-modalidade`) e um endpoint funcional sem tela (`/api/v1/top-aditivos`).
2. **Agregação pesada no navegador:** para plotar apenas ~10 barras anuais em `Escalada de custo` e 2 categorias em `Diversidade de vencedores`, o frontend baixava ~80 mil contratos (~15 MB) e ~44 mil processos (~8 MB) em JSON para filtrar e agregar em JavaScript.
3. **Baixa densidade analítica em gráficos específicos:** a pizza de 2 fatias em `Diversidade de vencedores` não mostrava a evolução temporal da concorrência licitatória, e a Home listava 10 links repetindo o menu sem exibir um gráfico executivo imediato.

---

## Decisões

### 1. Consolidação de 13 → 7 páginas por domínio com redirects `308`
A barra de navegação passa a expor 7 entradas diretas, sem dropdowns redundantes:

- **Início (`/`):** 6 KPIs (incluindo *Valor contratado* sem outliers e *Última atualização*), gráfico executivo de evolução anual (2016–2026), 2 achados e 4 atalhos temáticos.
- **Série Temporal (`/serie-temporal`):** série mensal, variação YoY e média móvel de 3 anos.
- **Aditivos (`/aditivos`):** unifica *Escalada de custo*, *Variação de custo por modalidade* e a tabela *Top 20 maiores aditivos* (`/api/v1/top-aditivos`).
- **Fornecedores (`/fornecedores`):** unifica *Concentração Top 10* e *Distribuição por porte*.
- **Segmentos (`/segmentos`):** unifica o gráfico Top 10 e a tabela pesquisável de contratos sob os mesmos filtros.
- **Órgãos (`/orgaos`):** unifica *Diversidade de vencedores* e *Perfil/Rankings de órgãos*.
- **Qualidade (`/qualidade`):** unifica o *Ranking de qualidade de dado por órgão* e a *Metodologia*.

Todas as 12 URLs legadas (`/graficos/*`, `/relatorios/*`, `/metodologia`) respondem `308 Permanent Redirect` para os novos destinos.

### 2. Agregação server-side no PostgreSQL
- Criados `GET /api/v1/escalada-custo/resumo` e `GET /api/v1/diversidade-vencedores/resumo` agregando diretamente sobre `marts.mart_escalada_custo` e `marts.mart_diversidade_vencedores`.
- Os payloads caem de ~15 MB / ~8 MB para ~1 KB (~10 linhas), mantendo os endpoints completos intactos para retrocompatibilidade e exportação.

### 3. Melhorias de DataViz e exportação CSV
- **Pizza → Barra empilhada 100% por ano** em `Diversidade de vencedores`, com marcação da Nova Lei de Licitações (Lei 14.133/2021).
- **Linha de referência legal de 25%** nos gráficos de *Escalada de custo* e *Variação média por modalidade* (patamar padrão de acréscimo contratual das Leis 8.666/1993 e 14.133/2021).
- **Exportação CSV (UTF-8 com BOM)** em `web/src/charts/csv.ts`, disponível nas tabelas de *Top 20 Aditivos*, *Contratos por Segmento* e *Qualidade por Órgão*.
- Padronização de rótulos de série (removendo nomes técnicos de coluna como `vl_total` dos tooltips).

---

## Consequências

- Navegação direta e mais enxuta (7 páginas coesas, zero duplicidade no menu).
- Carregamento instantâneo de `/aditivos` e `/orgaos` (especialmente em mobile).
- Preservação total de links antigos via redirects `308`.
