# Spec 063 — Diferença em cadastros reunidos, páginas de ramos, prazos e forma de contratação

## Tipo
[x] Nova feature  [x] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Corrigir o cálculo da diferença de valor nos contratos que reúnem cadastros de outras unidades gestoras,
criar páginas dedicadas para os 21 ramos de contratação (`/ramos` e `/ramos/{slug}`), adicionar a aba
"Terminam em breve" na lista de contratos e exibir a divisão por forma de contratação nas páginas de ano,
órgão, ramo e no filtro da lista.

Em produção desde 29/12/2026 (`1b937a7`, pipeline e API). Totais mantidos em 57.445 contratos e
R$ 37.238.409.793,05, com pago inalterado (R$ 32.745.112.011,34 na soma e R$ 33.923.604.442,33 em todos).

## Contexto
1. **Diferença em cadastros reunidos:** quando um contrato mudou de unidade gestora e teve seus registros
   unificados (`cadeia_mesma_data` e `repetido`), o valor na assinatura vem do primeiro cadastro enquanto o
   valor atualizado reflete apenas o cadastro mais recente. Comparar os dois produz aumentos ou reduções
   artificiais em "Mudanças de valor".
2. **Ramos:** os 21 ramos já existem nos contratos e na página inicial, mas ainda não tinham página própria
   com evolução anual, principais órgãos, empresas e contratos.
3. **Contratos perto do fim:** cidadãos e gestores precisam consultar quais contratos de bens e serviços em
   execução vencem nos próximos 3, 6 ou 12 meses a partir da data da carga do SIGEF.
4. **Forma de contratação:** a modalidade publicada pela fonte combina leis antigas e novas (Leis 8.666/1993,
   10.520/2002, 13.303/2016 e 14.133/2021) em 25 rótulos distintos além de registros sem modalidade. Um
   agrupamento único permite enxergar a distribuição por ano, órgão e ramo sem perder o nome exato na ficha
   do contrato.

## Regras de negócio

### 1. Diferença em cadastros reunidos
- Em todo contrato que reúne cadastros de outra unidade (`cadeia_mesma_data` e `repetido`), `vl_diferenca`
  fica nula. Ele sai de "Mudanças de valor", das somas de aumento e redução e do destaque de maior aumento.
- Exceção: `520001/2024CT000746` mantém `vl_diferenca`, pois conta pelo registro original que abrange o
  contrato inteiro.
- Na ficha do contrato, o campo "Diferença" é omitido nesses casos e "Valor atualizado" informa que reflete
  apenas o cadastro atual, sem incluir alterações dos cadastros anteriores. Em `160020/2022CT000712`, o
  rótulo "Valor original publicado" e o aviso de alterações posteriores permanecem.

### 2. Páginas de ramos
- `/ramos` lista os 21 ramos com valor, quantidade no ano escolhido (ou em todos os anos), variação sobre o
  mesmo período do ano anterior e participação no total, com escolha de ano e ordem.
- `/ramos/{slug}` exibe valor por ano desde 2016, maiores órgãos, maiores empresas (respeitando a proteção de
  pessoa física), maiores contratos do ano, divisão por forma de contratação e ligação para a lista filtrada.
- Menu inclui "Ramos" entre "Fornecedores" e "Contratos", sem rolagem lateral em 390 px.
- Ligações de ramo na página inicial apontam para `/ramos/{slug}` e "outros" para `/ramos`.
- Rotas antigas de segmento redirecionam para `/ramos`. Sitemap inclui `/ramos` e os 21 ramos.

### 3. Aba "Terminam em breve"
- Entra na aba: bens e serviços (`fl_bens_servicos`), dentro da soma (`fl_conta_no_total` e não posterior ao
  corte, excluindo atas), em execução na fonte (`ds_situacao in ('Em Execução', 'Em Execução Especial')`),
  com data de fim efetiva (`coalesce(dt_fim_atual, dt_fim)`) entre a data da carga do SIGEF e 3, 6 ou 12 meses
  depois (padrão: 3 meses).
- Obras ficam fora com aviso explícito na aba; contratos em execução com fim já passado ficam fora.
- Colunas: contrato, empresa, órgão, data de fim, valor na assinatura e pago, ordenados por fim mais próximo,
  mantendo busca, ramo, órgão, forma de contratação e exportação CSV.

### 4. Forma de contratação
- Regra única em macro dbt (`forma_contratacao`) produzindo 6 grupos: `Pregão`, `Concorrência`, `Dispensa`,
  `Inexigibilidade`, `Outras formas` e `Não informado`, sem alterar `normalizar_modalidade`.
- Teste dbt garante que todo nome da fonte cai em um grupo válido e avisa caso surja nome não mapeado
  direcionado a `Outras formas`.
- Exibição em tabela (quantidade, valor e participação) nas páginas de ano, órgão e ramo, com texto neutro
  esclarecendo que dispensa e inexigibilidade são previstas em lei e não indicam irregularidade por si sós.
- Filtro "Forma de contratação" na lista de contratos; ficha do contrato preserva o nome exato da fonte.

### 5. Objeto expansível
- Depois de acionar "Ver o objeto completo", o botão alterna para "Mostrar menos" mantendo o foco do teclado
  no controle.

## Critérios de aceite
- Totais inalterados: 57.445 contratos e R$ 37.238.409.793,05 por ano, ramo, órgão e empresa; pago total
  inalterado (R$ 32.745.112.011,34 na soma e R$ 33.923.604.442,33 em todos); manchete e destaques iguais.
- Páginas de ramo somam o total de cada ano; formas de contratação somam o total do ano, do órgão e do ramo
  no centavo.
- Nenhum campo da API ou coluna do CSV removido ou renomeado; campos novos entram no fim.
- Sem rolagem lateral em 390 px, tabelas acessíveis por leitor de tela e compatíveis com tema escuro.
- Testes automatizados cobrindo dbt, API e frontend, incluindo casos de borda.
