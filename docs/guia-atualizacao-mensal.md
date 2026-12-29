# Guia rápido — Atualização mensal

## Quando NÃO rodar
- **Entre 20 de dezembro e meados de janeiro:** a contabilidade do Estado está em encerramento/reabertura. A primeira carga do ano é no fim de janeiro.
- **Com outra execução em andamento:** a trava local (`.trava`) e a trava do banco impedem duas cargas simultâneas.
- **Se o portal retornar 401, 403, 429, 444 ou verificação humana:** o comando para imediatamente sem nova tentativa. Não insista no mesmo dia.
- **Nunca rode `dbt seed` em base real:** a trava `PERMITE_SEED_CONTRATOS` impede sobrescrita de `raw.contratos`.

## Como rodar (ordem completa)
1. Configure a pasta raiz fora de qualquer repositório git com permissão `0700` (`export ATUALIZACAO_RAIZ=<pasta>`) e o comando do dbt (`export ATUALIZACAO_DBT_CMD=<script>`).
2. **Prepare duas cópias locais a partir de um backup recente** (uma no papel de origem somente leitura e outra como cópia de trabalho): o `preparar` recusa qualquer banco de origem que não seja local, para nunca travar tabelas do banco de produção.
3. **Preparar (sempre em cópia local — nunca grava na origem):** baixa/valida o CSV, lê fichas dos originais trocados (`--ler-fichas`) e classificação dos meses novos (`--classificar`), grava na cópia local, roda `dbt run` + `dbt test` e gera o resumo real + CSVs de detalhe sem PII na pasta `AAAA-MM-DD/`:
   ```bash
   ingest preparar --raiz "$ATUALIZACAO_RAIZ" --origem-db <copia_origem_local> --copia-db <copia_trabalho_local> \
     --dbt-cmd "$ATUALIZACAO_DBT_CMD" --base "$PORTAL_API_BASE" --classificar --ler-fichas
   ```
   (Para usar um CSV já baixado, passe `--csv <arquivo> --data-download AAAA-MM-DD --periodo-ate AAAA-MM-DD`; para documentos, `--docs-manifesto <manifesto.json>` ou `--baixar-docs`.)
4. Leia `AAAA-MM-DD/resumo.txt` inteiro e os CSVs de detalhe (`detalhes-originais.csv`, `detalhes-regras.csv`, `detalhes-reconferir.csv`, `detalhes-duvidas.csv`). Se aceitar decisões interativas (fichas fechadas, destaques ou unidades sucessoras), o `preparar` reexecuta o dbt na cópia e mostra o resumo atualizado antes de salvar o manifesto.
5. **Aplicar (após revisar o resumo):** confere os hashes dos arquivos e a impressão digital do banco de destino, exibe o resumo e exige `sim` exato (qualquer outra resposta ou Enter vazio cancela sem gravar). Faz backup testado (`pg_dump` + SHA-256 + restauração em banco temporário local), guarda `raw.*`/`control.*`, grava os dados, roda `dbt run`/`test` nos esquemas `*_novo`, confere os totais no centavo (total, por ano e pago), faz a troca atômica e testa o site:
   ```bash
   ingest aplicar --raiz "$ATUALIZACAO_RAIZ" --pasta "$ATUALIZACAO_RAIZ/AAAA-MM-DD" \
     --destino-db <destino> --dbt-cmd "$ATUALIZACAO_DBT_CMD" --site-url <url>
   ```
   (Para produção real ou qualquer destino não local, adicione `--producao` e `--site-url` obrigatório.)
6. **Atalho em um comando:** `ingest atualizar-mensal` executa `preparar` e `aplicar` em sequência com as mesmas opções (`--so-resumo` para no `preparar`).

## O que olhar no resumo
- **CONFIRA PRIMEIRO (topo):**
  - Sistema vazio (ex.: SICOP sem obras) — a data dele não avança e os dados anteriores ficam.
  - Ano fechado que mudou ou total do site que caiu.
  - Colunas novas no CSV (não bloqueiam, mas merecem inspeção).
  - Contratos com valor original trocado pela fonte (o valor anterior é mantido automaticamente e a conta da ficha aparece logo abaixo).
  - Contratos com outra gestão (`cdgestao`), listas conferidas que mudaram (`reconferir`) e cadastros tardios novos sem data de alteração.
  - Novo destaque da página inicial sem conferência — use `ingest registrar-conferencia --tipo <tipo> ... --texto <txt> --fonte <fonte>` para aprovar sem mudar código.
  - Pares candidatos de unidades sucessoras com 3+ contratos em comum — responda no `preparar` ou use `ingest decidir-unidade --origem <ug1> --destino <ug2> --decisao sim|nao|depois`.

## Como desfazer
Um único comando inspeciona a última execução, avisa se houver conferências aceitas depois dela, exige `sim` exato e reverte em **uma única transação** esquemas (`staging`, `intermediate`, `marts`), tabelas brutas (`raw.*`, `control.*`), datas dos sistemas e o acervo local:
```bash
ingest desfazer --destino-db <destino> --acervo "$ATUALIZACAO_RAIZ/acervo"
```
Se os esquemas `*_anterior` não existirem mais, restaure a partir do arquivo `backup-antes.dump` validado na pasta da execução.
