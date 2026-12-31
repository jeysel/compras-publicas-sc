# Spec 067: explicação da ata de registro de preço

## Tipo
[ ] Nova feature  [ ] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

Publicada em produção em 31/12/2026.

## Resumo
Corrige os textos que tratam a ata só como limite de compra ou dizem que ela não é compromisso.
Só textos: nenhum número, soma, filtro ou regra muda.

## Contexto
A Metodologia dizia que a ata "não é gasto nem compromisso". A
[Lei 14.133/2021](https://www.planalto.gov.br/ccivil_03/_ato2019-2022/2021/lei/l14133.htm), lida no
Planalto em 31/12/2026, diz outra coisa:

- **Art. 6º, XLVI:** a ata é "documento vinculativo e obrigacional, com característica de compromisso
  para futura contratação".
- **Art. 83:** os preços registrados implicam "compromisso de fornecimento nas condições
  estabelecidas", mas não obrigam a Administração a contratar.

## Requisitos
- **R1.** Em "Limite da ata", a Metodologia diz o que a ata registra, que o fornecedor se compromete
  com as condições, que o órgão não é obrigado a comprar e que por isso ela não é gasto nem entra
  nas somas.
- **R2.** Nenhum texto do site diz que a ata não é compromisso, nem a resume a "limite de compra".
- **R3.** O motivo da ata nas respostas da API e no CSV diz que ela fixa preços e condições, mas não
  obriga o órgão a comprar. O código `ata` do motivo não muda, e a tela continua sem mostrar esse texto.
- **R4.** Os rótulos "Limite da ata" e "Ata de registro de preço" não mudam.
- **R5.** As respostas da API, os CSVs e as somas são iguais antes e depois, salvo o texto do R3.

## Textos revisados e mantidos
- `como-foi-feito.html`: as atas "parecem gasto" em uma soma simples. Está certo: elas não são gasto.
- `detalhes.ts`: "É o máximo que pode ser comprado, não um gasto. Não entra nas somas." Descreve o
  valor, não a natureza da ata, e não nega o compromisso do fornecedor.
- `marts_site_novo.yml` e as descrições da API: falam do valor da coluna ou do filtro, não da natureza
  da ata.

## Fora do escopo
Regras, filtros, colunas, nomes de campos e as specs antigas, que ficam como histórico.

## Referências de código
- `api/webembed/templates/metodologia.html`: seções 2 e 5.
- `api/internal/site/contratos.go`: `textosFora`, conferido em `nomes_test.go`.
- `dbt/models/marts/mart_contrato.sql`: só o comentário.
- `docs/steering/compras-publicas.md`: tabela "O que entra nas somas do site".

## Ver também
- [Spec 051](../051-modelo-dados-site-novo/spec.md): a ata fora das somas.
- [Spec 053](../053-fora-da-soma/spec.md): os motivos da aba "Fora da soma".
