# Spec 062 — Contratos contados em dobro entre unidades, ramo de software e aviso de pagamentos

## Tipo
[ ] Nova feature  [x] Melhoria  [x] Bug fix  [ ] Refatoração  [ ] Spec retroativa

## Status
[ ] draft  [ ] em implementação  [x] implementado  [ ] arquivado

## Resumo
Evitar contagem dupla na soma do site quando um contrato acompanha a mudança de unidade gestora do órgão,
corrigir a classificação de software no código oficial 184 e avisar quando um órgão publicou quase todos
os pagamentos de anos anteriores sem o número do contrato.

Em produção desde 29/12/2026 (`e625225`, pipeline e API). Totais atualizados para 57.445 contratos e
R$ 37.238.409.793,05, mantendo o pago total inalterado (R$ 32.745.112.011,34 na soma e
R$ 33.923.604.442,33 em todos).

## Contexto
Reformas administrativas mudaram o código de unidade gestora de diversos órgãos estaduais (ex.: Detran
`410012→160020`, Santur/Setur `410011→270032→320001`, FCC `230022→410009→270033→410070`, Defesa Civil
`550091→410092→350091`, SEC `410013→340001`, Deinfra→SIE `530025→530001`). Como `int_contratos_grupo`
agrupa apenas dentro da mesma unidade gestora, contratos recadastrados na unidade nova contavam duas vezes
na soma do site — caso de `160020/2022CT000693` e `410012/2021CT001975` (R$ 43.888.999,20 cada).

Além disso, contratos do código oficial `184` ("Serviços de Desenvolvimento e Manutenção de Software") com
resumo genérico (como `2021CT001654`) iam para "Equipamentos e outros serviços de TI" antes da leitura do
objeto. E duas unidades gestoras (Fundo Estadual de Saúde até 2022 e Defensoria Pública até 2019)
publicaram quase todos os pagamentos sem número de contrato.

## Regras de negócio
1. Um contrato conta uma vez só, no ano da assinatura, pelo valor na assinatura.
2. Quando um órgão muda de unidade gestora, o recadastro na unidade nova é o mesmo contrato, e não dinheiro novo.
3. Renovação ou aditivo com número próprio continua sendo dinheiro novo e entra na soma.
4. O pago é somado uma vez só. O empenhado nunca é somado entre anos.
5. Na dúvida, nada muda e o caso é listado para conferência.

## Requirements (EARS)

### Parte A — Mesmo contrato em duas unidades
- R1: THE SYSTEM SHALL manter uma lista versionada (`stg_unidades_sucessoras`) de pares de unidades
  gestoras que transferiram contratos, com origem, destino, período e prova (lei oficial conferida na
  fonte com artigo e endereço, ou ao menos 3 contratos em comum entre as duas unidades), cobrindo também
  obras do SICOP e cadeias de três ou mais unidades. Pares conferidos um a um sem regra geral (como
  `520087/2026CT001965` como saldo de `520001/2024CT000746`) entram explicitamente em
  `int_contratos_mudanca_unidade`.
- R2: THE SYSTEM SHALL ligar em modelo próprio (`int_contratos_mudanca_unidade`), sem alterar a garantia
  de unidade única de `int_contratos_grupo`, registros de um par da lista quando todas estas condições
  forem verdadeiras:
  - mesma empresa pela raiz do CNPJ;
  - mesmo número de documento legal (ou mesmo número de obra no SICOP), ou mesmo edital e processo;
  - assinaturas a até 30 dias uma da outra;
  - nenhum sinal contrário de lote ou item diferente.
- R3: Cada registro entra em no máximo um par por transição; cadeias de três ou mais unidades resolvem o
  destino final que conta.
- R4: Usando o valor na assinatura já corrigido (spec 058):
  - **Repetido** (diferença de até 1%): conta só o registro da unidade nova; o antigo vai para "Fora da
    soma" com motivo `mudou_unidade` ("O mesmo contrato continuou em outra unidade") e link para o novo;
    o novo exibe link para o antigo.
  - **Cadeia com mesma data de assinatura e mesmo documento**: junta toda a cadeia (incluindo pares
    `repetido` e `saldo_transferido` ligados a ela). Conta apenas o registro mais novo, pelo valor na
    assinatura do primeiro cadastro da cadeia (com exceção: se o valor do primeiro cadastro for menor que
    25% do maior valor na assinatura da cadeia, conta o maior). Os demais registros da cadeia saem da soma
    com `mudou_unidade`, com links nos dois sentidos e execução reunida no registro que conta. O equivalente
    a 12 meses usa o prazo do registro que deu o valor; a tabela parcial de alterações não é exibida.
  - **Saldo transferido isolado** (encerrado com saldo e novo entre 80% e 125% do saldo): o antigo conta
    pelo valor final e o novo pelo próprio valor.
  - **Data ou documento diferente** (quando o valor não se repete) ou **Anos diferentes**: ambos continuam
    contando.
- R5: IF o registro da unidade nova já estiver fora da soma por outro motivo, THEN o antigo continua contando.
- R6: Nos casos `repetido`, THE SYSTEM SHALL juntar os pagamentos e os empenhos (por ano) dos dois números
  no registro que conta, sem somar duas vezes.
- R7: Nenhum registro é apagado; a busca continua encontrando ambos.

### Parte B — Ramo de software (código 184)
- R8: Para o código `184`, THE SYSTEM SHALL ler o objeto completo antes de decidir por resumo genérico e
  reclassificar para software apenas quando o objeto indicar com clareza desenvolvimento, manutenção ou
  suporte de software/sistema, licença/assinatura/SaaS ou antivírus. Objetos genéricos permanecem no ramo
  anterior (sem usar "Desenvolvimento de software" como padrão). Equipamentos, infraestrutura, garantia de
  servidor/firewall, site de contingência, telefonia IP, rede, VPN, link de dados, backbone, certificado
  digital, torno e cromatografia não vão para software.
- R9: `2021CT001654` SHALL ir para "Manutenção e suporte de software"; `160097/2024CT000764` SHALL ficar
  em "Equipamentos e outros serviços de TI"; `480091/2023CT005431` SHALL ficar em "Saúde e medicamentos".
  O total do site não muda por causa desta parte.

### Parte C — Aviso sobre pagamentos sem número de contrato e cadastros tardios
- R10: Para unidades em lista versionada cujo dado comprove quase todos os pagamentos publicados sem
  número de contrato até determinado ano (`480091` até 2022 e `150001` até 2019), THE SYSTEM SHALL exibir
  aviso neutro na página do órgão (junto do gráfico), na página do contrato assinado até esse ano (junto
  do pago) e na Metodologia, sem ligar pagamentos por texto livre.
- R10b: Para contratos com cadastro muito posterior à assinatura que passaram nos testes de documento
  assinado, THE SYSTEM SHALL aplicar o valor e a vigência do documento (`stg_ficha_assinatura` e
  `stg_conferencia_registro`). Para os demais contratos com sinal concreto e sem documento que resolva,
  THE SYSTEM SHALL manter o valor publicado e exibir aviso neutro na página do contrato a partir de lista
  versionada gerada por script, explicando o caso na Metodologia sem citar quantidade.

### Compatibilidade e qualidade
- R11: A API publicada antes desta entrega SHALL continuar funcionando com as tabelas novas.
  Nenhuma coluna, campo da API ou coluna de CSV é apagada nem renomeada; campos novos entram no fim.
- R12: A soma por ano, ramo, órgão e empresa é igual ao total do site. `dbt run` termina em até 600 s;
  `dbt test`, testes da API e testes do site passam sem falha.

## Ver também
- [[051-modelo-dados-site-novo]]
- [[053-fora-da-soma]]
- [[055-empenhado-e-pago-por-contrato]]
- [[056-ramo-pela-classificacao-oficial]]
- [[058-valor-na-assinatura]]
- [[059-assinado-e-pago-por-ano]]
