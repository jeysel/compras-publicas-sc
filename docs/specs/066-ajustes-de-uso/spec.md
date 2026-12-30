# Spec 066: ajustes de uso do site

## Tipo
[ ] Nova feature  [x] Melhoria  [ ] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

Publicada em produção em 30/12/2026.

## Resumo
Sete ajustes pequenos nas telas. Nenhuma página nova, nenhum item novo no menu, nenhuma biblioteca
e nenhum número diferente.

## Requisitos

### 1. Filtros ativos em `/contratos`
- Acima da contagem, um botão para cada filtro ativo, que remove só ele: busca, motivo, ramo, órgão,
  ano, forma, tipo, faixa de valor e empresa. Prazo e ordem ficam de fora. Sem filtro, a linha some.
- `/api/v1/contratos` ganha o campo opcional `empresa`, com o nome da página da empresa, também
  quando a lista vem vazia. Empresa não encontrada aparece pela raiz do CNPJ.
- Depois de remover, o foco vai para o próximo filtro ou, se não houver, para a contagem.

### 2. Mapa do dinheiro
- Até 680px, o detalhe do bloco fica acima do mapa, com altura reservada e texto cortado em linhas
  fixas. O valor vem antes do nome da empresa, para não ser cortado. O link do contrato aparece
  sempre.
- Com o mouse, passar mostra e clicar fixa. Clicar em outro bloco troca; clicar no mesmo ou apertar
  Esc solta. As setas do teclado continuam como antes.
- Bloco sem texto também muda de aparência ao passar o mouse.

### 3. Faixa de valor na lista
- `/api/v1/contratos` e o CSV ganham `faixa`, com as chaves de `mart_home`: `ate-100-mil` (inclusive),
  `de-100-mil-a-1-milhao`, `de-1-a-10-milhoes` e `a-partir-de-10-milhoes` (inclusive).
- Compara `vl_conta` e traz só o que entra na soma. Vale só na aba "Todos" e sem atas: fora disso, a
  API ignora o filtro, como já faz com o motivo, e a tela o tira do endereço.
- As faixas do mapa e a tabela dele levam à lista do ano do corte. Para esse ano, a quantidade e a
  soma de cada faixa na lista são iguais às da página inicial.

### 4. Outros anos em `/anos/{ano}`
- A lista de anos fica logo abaixo do título e sai do fim da página.

### 5. Gráfico anual
- A coluna inteira ganha um fundo leve ao passar o mouse ou receber o foco. Sem linhas de grade.

### 6. "Fora da soma" na ficha
- O aviso de registro que não entra nas somas tem borda na cor do texto, fundo leve e começa com
  "Fora da soma." em negrito. Os outros avisos não mudam.

### 7. Acabamento
- Borda mais discreta no botão de tema, com o mesmo texto e a mesma área de toque de 44px.
- Transição curta de opacidade ao recarregar a lista, desligada com `prefers-reduced-motion`.

## Fora do escopo
Menu, faixa "Do requisito à tela", paginação, seletor de órgão, busca no cabeçalho, página `/anos`,
CSV de ramos e gráficos novos. dbt, `ingest` e banco não mudam.

## Ver também
- [Spec 051](../051-modelo-dados-site-novo/spec.md): as faixas e as somas da página inicial.
- [Spec 053](../053-fora-da-soma/spec.md): o que fica fora da soma.
- [ADR-003](../../adr/003-site-por-pergunta-e-sistema-visual-proprio.md): o significado das cores.
