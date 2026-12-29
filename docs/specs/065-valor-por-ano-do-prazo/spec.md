# Spec 065 — Valor do contrato distribuído pelos anos do prazo

## Tipo
[x] Nova feature  [x] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Distribuir o valor na assinatura de contratos de bens e serviços pelos anos de sua vigência
original, exibindo a parcela estimada por ano na página do contrato e uma nova seção na página
do ano, sem alterar manchetes, totais ou o valor que conta de cada contrato. Inclui também duas
correções de rótulo e texto na página do contrato para recadastros e renovações com valor total.

## Contexto
Contratos de serviços contínuos podem ter vigência original de até 5 anos (e casos específicos de
até 10 anos). O site contabiliza o valor inteiro no ano da assinatura e calcula o equivalente a
12 meses, mas ainda não mostra quanto cabe a cada ano do prazo na assinatura.

## Regras de negócio

### 1. Cálculo da parcela por ano (`mart_contrato_parcela_ano`)
- Fórmula: `parcela_ano = vl_conta * dias_no_ano / dias_totais`.
- O prazo considerado é o da assinatura (`dt_inicio_prazo` a `dt_fim_assinatura`), o mesmo usado
  no equivalente a 12 meses, contando inclusive o primeiro e o último dia (`fim - inicio + 1`).
- Prorrogações não entram no cálculo (alteram o valor atualizado, não o valor na assinatura).
- Arredondamento em centavos com a sobra colocada na última parcela, garantindo que a soma das
  parcelas de cada contrato seja igual a `vl_conta` no centavo.
- **Entram na divisão:** contratos de bens e serviços que entram na soma (`fl_conta_no_total` e
  `fl_bens_servicos`), com prazo confirmado (`fl_prazo_confirmado`), contados pelo valor original
  ou na assinatura (`origem_valor in ('original', 'assinatura')`), e com prazo original de até
  10 anos e 1 mês (`dt_fim_assinatura <= dt_inicio_prazo + interval '10 years 1 month'`).
- **Ficam fora da divisão:** obras, atas, contratos sem prazo confirmado, contratos contados pelo
  valor final ou empenhado, e contratos com prazo original superior a 10 anos e 1 mês. Esses
  contratos continuam na soma normalmente no ano da assinatura, sem alteração de datas ou valores.
- Modelo dbt próprio (`mart_contrato_parcela_ano`), com uma linha por contrato e ano; a API apenas
  consulta o resultado.

### 2. Página do contrato
- Em contratos de bens e serviços na soma com prazo na assinatura acima de 13 meses:
  - Na tabela **"Empenhado e pago por ano"**, acrescentar a coluna **"Parcela estimada pelo prazo"**,
    incluindo anos futuros até o fim do prazo na assinatura.
  - Ano futuro exibe traço (`–`) em empenhado e pago (nunca zero). Ano após o prazo original exibe
    traço (`–`) na parcela.
  - Contrato sem nenhum pagamento também exibe a tabela.
  - O gráfico continua apenas com empenhado e pago, sem barras para anos futuros.
  - Nota explicativa: *"O valor na assinatura dividido igualmente pelos dias do prazo. É uma conta
    do site: o Estado não publica essa divisão, e o pagamento pode seguir outro ritmo."* com link
    para a Metodologia.
  - Se o prazo original passar de 10 anos e 1 mês, não mostrar a coluna; exibir a linha: *"O prazo
    publicado passa de 10 anos. Não dividimos o valor, porque ele pode cobrir só parte desse prazo."*
  - Não calcular diferença nem percentual entre parcela estimada e pago.

### 3. Correções de rótulo e texto na página do contrato
1. **Recadastro com original alterado:** quando o contrato é recadastro (`fl_recadastrado` ou
   cadastros reunidos cujo valor que conta vem de cadastro anterior e diverge do original publicado
   do cadastro atual), usar o rótulo **"Valor na assinatura"** em vez de "Valor original publicado",
   e unificar os dois avisos em um só: *"Este contrato foi recadastrado com outro número. Contamos
   o valor do primeiro cadastro (<número com link>). O cadastro atual publica <valor original> como
   valor original, que já inclui alterações posteriores à assinatura."*, mantendo fonte e data.
2. **Renovação com valor total:** quando o contrato tem período novo registrado
   (`dt_inicio_periodo_novo` / `dt_fim_periodo_novo`), exibir o rótulo **"Valor do período novo"**
   com a vigência do período novo no topo/card, e na ficha exibir a vigência do período novo e,
   abaixo, o prazo publicado pelo portal. A parcela por ano usa o período novo.

### 4. Página do ano (`/anos/{ano}`)
- Nova seção: **"Para quais anos vale o que foi assinado em {ano}"**.
- Inclui apenas contratos de bens e serviços assinados naquele ano (com a mesma data de corte das
  demais somas no ano atual) que entraram na divisão, de qualquer duração.
- Frase no topo: *"Dos R$ X em bens e serviços assinados em {ano}, R$ Y valem para {ano+1} em diante."*
  (onde X é o total com divisão possível).
- Tabela com ano, valor e quantidade de contratos:
  - Anos anteriores ao ano de assinatura (quando início < ano de assinatura) agrupados em
    **"Anos anteriores"**.
  - Anos a partir do sexto após a assinatura agrupados em **"{ano+6} em diante"**.
- Abaixo, linha com os contratos de bens e serviços do ano que ficaram sem divisão, com quantidade,
  valor e motivo, de forma que parcelas + sem divisão = total de bens e serviços do ano no centavo.
- Texto explicativo: *"Estimativa pelo prazo na assinatura. Não desconta contratos encerrados antes
  do prazo nem inclui prorrogações. Não é previsão de gasto. Obras ficam fora."* com link para a
  Metodologia.
- Nenhuma alteração na página inicial.

### 5. Metodologia e API
- Junto de **"Equivalente a 12 meses"** na Metodologia, explicar em até quatro frases a conta, o
  que fica fora e que não é dado oficial, com âncora ligada pelas páginas de contrato e de ano.
- Novos campos da API entram sempre no fim dos structs/JSON. Nenhuma coluna adicionada ao CSV.

## Critérios de aceite
- CI verde e todos os testes passando (dbt, API e frontend).
- Totais, contratos, pago, manchete e destaques inalterados por ano, ramo, órgão, empresa e forma
  de contratação.
- Soma das parcelas de cada contrato igual a `vl_conta` no centavo; em cada ano, parcelas mais
  sem divisão iguais ao total de bens e serviços no centavo.
- Nenhum campo da API ou coluna do CSV removido, renomeado ou alterado.
- Layout sem rolagem lateral em 390 px, tabelas acessíveis e suporte a tema escuro.
- Testes cobrindo todos os casos de borda do cálculo, recadastro e renovação com valor total.
