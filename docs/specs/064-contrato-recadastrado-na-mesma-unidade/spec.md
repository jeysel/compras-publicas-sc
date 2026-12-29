# Spec 064 — Contrato recadastrado com outro número na mesma unidade

## Tipo
[x] Nova feature  [x] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Identificar e unificar contratos recadastrados com outro número dentro da mesma unidade gestora e gestão
(sem novo período nem dinheiro novo), mantendo na soma apenas o registro mais recente pelo valor na
assinatura do primeiro cadastro, reunindo empenhos e pagamentos, e aplicando ajustes pontuais na tabela de
forma de contratação, no título da página de ramos e na Metodologia.

## Contexto
A spec 062 tratou contratos que mudaram de unidade gestora quando o órgão mudou de código. Na mesma unidade
gestora e gestão, porém, alguns contratos também ganham um novo número no SIGEF durante a execução — seja
por recadastro com o mesmo valor, seja por abertura de um segundo número com o saldo restante da mesma
vigência. Ao mesmo tempo, é comum órgãos abrirem um número novo a cada renovação ou exercício anual com o
mesmo documento legal, edital, processo e data de início, o que representa dinheiro novo e deve continuar
contando.

## Regras de negócio

### 1. Busca de candidatos
- Chave do contrato: `(cod_unidade_gestora, cod_gestao, nu_contrato)`. O número do contrato pode se repetir
  em outra unidade ou gestão; número igual nunca prova recadastro.
- Candidatos são grupos de registros do SIGEF que entram na soma (excluindo atas) com mesma unidade gestora,
  mesma gestão, mesma empresa (raiz do CNPJ ou identificador), mesmo número de documento legal normalizado,
  mesma data de assinatura e mesma data de início, cadastrados em momentos diferentes (ano do número
  diferente ou data de inclusão com mais de 60 dias de diferença).

### 2. Classificação
- **`recadastro`:** mesmo objeto, mesma data de fim original (`dt_fim`) com prazo original de até 5 anos
  (prazos acima de 5 anos ficam fora da regra automática, como `duvida`), sem prorrogação prévia registrada
  no cadastro antigo (`dt_fim_atual <= dt_fim`), sem pagamento paralelo por mais de 2 meses, sem que o
  cadastro antigo tenha exaurido o valor original em pagamentos (`< 90%`), e com valor do cadastro novo
  compatível com o valor na assinatura do primeiro cadastro ou com o saldo dele (até 115% do primeiro).
  Quando um registro não tem empenho nem pagamento ao lado de outro que paga, só é `recadastro` se objeto,
  vigência (original e atual) e valor forem idênticos. Casos conferidos em que o número mudou dentro do
  primeiro ano e o novo recebeu o valor acumulado entram em lista versionada com prova.
- **`renovacao`:** fim original maior no número novo, ou cada número cobrindo um período/exercício com valor
  próximo do pago nele. Todos continuam contando.
- **`renovacao_com_total`:** o número novo surgiu em renovação (fim original maior), mas o valor publicado
  soma também períodos anteriores. Nunca é corrigido por regra automática: casos conferidos entram na lista
  versionada (`stg_renovacao_valor_total`) contando apenas o valor e o prazo do período novo, com diferença
  omitida e ligação para o primeiro cadastro.
- **`lote`:** objeto, lote, regional ou local diferente, grupos com mais de 3 registros (viaturas/unidades),
  ou pagamentos simultâneos por mais de 2 meses. Todos continuam contando.
- **`duvida`:** falta prova suficiente para classificar como `recadastro`. Não é alterado.

### 3. Como contar o `recadastro`
- Conta o registro mais recente do grupo. Os anteriores saem da soma com `motivo_fora = 'outro_numero'`
  (rótulo **"Continuaram em outro número"**), com ligações nos dois sentidos.
- O valor que conta é o da **assinatura do primeiro cadastro** (já corrigido pela spec 058 e por documentos
  lidos), nunca o valor final nem o saldo, e sem aplicar a exceção de 25% da spec 062.
- Integração com a spec 062 e com a regra de saldo (`int_contratos_valor`): nenhum contrato é tratado duas
  vezes; quando o registro antigo antes contava pelo valor final ou empenhado por saldo transferido na mesma
  vigência, a cadeia inteira passa a contar uma única vez pelo primeiro cadastro.
- O ano de assinatura não muda. Pago e empenhado dos registros anteriores são reunidos no registro que conta
  (o empenhado continua sem soma entre anos).
- `vl_diferenca` fica nula (`fl_juntou_cadastros = true`), com o mesmo aviso da spec 063 em "Valor atualizado".
- O equivalente a 12 meses (`vl_equivalente`) usa o prazo do registro que forneceu o valor.
- Contratos que passam a contar pelo primeiro cadastro saem da lista de cadastro tardio.
- Na ficha do contrato que conta: *"Este contrato foi recadastrado com outro número. Contamos o valor do
  primeiro cadastro (número, com link)."*

### 4. Ajustes pontuais de interface e texto
- **Tabela "Forma de contratação":** quando houver obras em `"Não informado"`, exibir a nota *"As obras vêm
  de um sistema que não informa a forma de contratação."* e manter `"Não informado"` na última linha, mesmo
  quando seu valor for maior.
- **Página `/ramos`:** alterar o título de `"Em que o Estado gasta"` para `"Em que o Estado contrata"`.
- **Metodologia:** explicar a regra de recadastro na mesma unidade em português simples e atualizar o
  histórico, sem informar quantidades conferidas.

## Critérios de aceite
- Modelos dbt, testes de unidade e asserções passando sem erros ou avisos.
- Testes de unidade cobrindo: recadastro com valor igual, recadastro com valor maior por incluir alterações,
  recadastro em três números, recadastro ligado a cadeia da spec 062, recadastro com regra de saldo,
  renovação com mesma data de início, lotes iguais no mesmo dia, dois números pagando juntos e dúvida.
- Somas por ano, ramo, órgão, empresa e forma de contratação batem com o total no centavo.
- Total pago inalterado na soma e em todos os registros.
- Nenhum campo da API ou coluna de CSV apagado ou renomeado.
- Testes Go (unitários e de integração) e frontend verdes, com CI passando no PR.
