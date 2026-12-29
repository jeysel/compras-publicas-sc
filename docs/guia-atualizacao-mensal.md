# Guia rápido — Atualização mensal

## Quando NÃO rodar
- **Entre 20 de dezembro e meados de janeiro:** a contabilidade do Estado está em encerramento/reabertura. A primeira carga do ano é no fim de janeiro.
- **Com outra execução em andamento:** a trava local e a trava do banco impedem duas cargas simultâneas.
- **Se o portal retornar 401, 403, 429, 444 ou verificação humana:** o comando para imediatamente sem nova tentativa. Não insista no mesmo dia.
- **Nunca rode `dbt seed` em base real:** a trava `PERMITE_SEED_CONTRATOS` existe para impedir sobrescrita de `raw.contratos`.

## Como rodar
1. Configure a pasta raiz fora de qualquer repositório git com permissão `0700` (`export ATUALIZACAO_RAIZ=<pasta>`).
2. Faça o ensaio e gere o resumo sem gravar em produção:
   ```bash
   ingest atualizar-mensal --raiz "$ATUALIZACAO_RAIZ" --so-resumo
   ```
   (Para usar um CSV já baixado, passe `--csv <arquivo> --data-download AAAA-MM-DD --periodo-ate AAAA-MM-DD`.)
3. Leia o resumo inteiro na tela (e na pasta `AAAA-MM-DD/resumo.txt`).
4. Se estiver tudo certo, execute a atualização completa e digite exatamente `sim` quando pedido (qualquer outra resposta ou Enter vazio cancela sem gravar):
   ```bash
   ingest atualizar-mensal --raiz "$ATUALIZACAO_RAIZ"
   ```
5. Monte e teste o dbt nos esquemas novos (`DBT_SCHEMA_SUFFIX=_novo dbt run && DBT_SCHEMA_SUFFIX=_novo dbt test`) antes de ativar a troca atômica.

## O que olhar no resumo
- **CONFIRA PRIMEIRO (topo):**
  - Sistema vazio (ex.: SICOP sem obras) — a data dele não avança e os dados anteriores ficam.
  - Ano fechado que mudou ou total do site que caiu.
  - Colunas novas no CSV (não bloqueiam, mas merecem inspeção).
  - Contratos com valor original trocado pela fonte (o valor anterior é mantido automaticamente).
  - Contratos de listas conferidas que mudaram na fonte (`reconferir`).
  - Novo destaque da página inicial sem conferência (`maior_contrato`, `maior_fornecedor`, `maior_aumento`) — use `ingest registrar-conferencia` para aprovar texto e fonte sem mudar código.
  - Pares candidatos de unidades sucessoras com 3 ou mais contratos em comum — use `ingest decidir-unidade --decisao sim|nao|depois`.
- **Corpo:** datas de SIGEF e SICOP, contratos novos/alterados, somas por ano, contratos que entraram ou saíram da soma por regra (≥ R$ 1 milhão listados um a um), casos de renovação com valor total e casos de `duvida`.

## Como desfazer
Um único comando reverte esquemas (`staging`, `intermediate`, `marts`), tabelas brutas (`raw.*`, `control.*`), datas dos sistemas, conferências aceitas e o acervo local:
```bash
ingest desfazer --acervo "$ATUALIZACAO_RAIZ/acervo"
```
Se os esquemas `*_anterior` não existirem mais (após uma atualização seguinte), restaure a partir do backup lógico feito antes da carga.
