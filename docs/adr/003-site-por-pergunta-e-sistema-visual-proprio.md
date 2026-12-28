# ADR-003 — Quatro páginas por pergunta, sistema visual próprio e valor na assinatura

- **Data:** 2026-12-27
- **Status:** Aceita
- **Specs relacionadas:** [051 — Modelo de dados](../specs/051-modelo-dados-site-novo/spec.md), [052 — Site por pergunta](../specs/052-site-por-pergunta/spec.md)
- **Substitui em parte:** [ADR-001](001-consolidacao-dashboard-dataviz-e-agregacao-sql.md) (organização em 7 páginas e uso de ECharts nas telas)

## Contexto

O site tinha 7 páginas organizadas por tipo de análise (série temporal, aditivos,
segmentos). Quem chegava com uma pergunta simples precisava saber em qual análise
ela estava. O mesmo total aparecia com valores diferentes conforme a página, porque
umas somavam o valor atual e outras o original, e atas de registro de preço
entravam como se fossem gasto.

A spec 051 criou tabelas em que cada contrato conta uma vez. Faltava um site que as
usasse.

## Decisão

1. **Quatro páginas de dados, uma por pergunta:** quanto foi contratado, quem compra,
   quem fornece, o que foi contratado e o que mudou. Órgão, empresa e contrato
   ganham página própria. Metodologia e Como foi feito são textos. Endereços antigos
   respondem `308` direto ao destino final.
2. **Sistema visual próprio** no lugar do Material 3: fonte Archivo servida pelo
   site, linha fina e espaço em vez de cartões, e duas cores de dado com significado
   fixo (azul é bens e serviços, ocre é obras).
3. **Valor na assinatura é a medida oficial** de somas, médias e rankings. O valor
   atual aparece só na ficha do contrato e nas abas de aumentos e reduções. Exceção
   na spec 051: o registro encerrado que passou o saldo para outro número.
4. **Barras e mapa em HTML e CSS**, sem biblioteca de gráficos.
5. **Só fatos na tela.** Valor que sai da conta aparece como "valor em conferência",
   com o motivo e o link da fonte. Os destaques só aparecem depois de conferidos na
   página do contrato no portal, no Diário Oficial ou em notícia da licitação, e o segundo colocado nunca ocupa o lugar do primeiro.

## Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| Manter as 7 páginas e trocar só os dados | O leitor continuaria tendo de conhecer a análise antes da pergunta |
| Uma página só, com tudo | Pesada no celular e sem endereço para compartilhar um órgão ou contrato |
| Manter o Material 3 com cores novas | Os componentes são feitos para aplicativo; aqui o conteúdo é texto, número e tabela |
| Valor atual como medida oficial | Muda com o tempo: o mesmo ano daria total diferente a cada carga e favoreceria anos antigos, que já receberam prorrogações |
| Valor pago | É o número ideal, mas não está no arquivo aberto |
| Manter ECharts só na página inicial | Dois gráficos simples não justificam a biblioteca; HTML dá texto selecionável, foco por teclado e tema sem código extra |
| Framework de interface (React, Svelte) | As páginas são listas e textos; o que há de estado cabe na URL |
| Remover os endpoints antigos | Alguém pode usar a API; ficam marcados como `deprecated` |

## Consequências

- O total de cada ano é o mesmo em todas as páginas, no CSV e na API nova.
- Os números do site mudam em relação à versão anterior, porque a medida e as regras
  de contagem mudaram. A metodologia explica.
- Os endpoints antigos continuam com a medida antiga, e as marts deles continuam
  sendo calculadas.
- Um gráfico mais complexo no futuro terá de ser escrito à mão ou reabrir esta decisão.
