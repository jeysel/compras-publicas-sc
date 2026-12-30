# Guia rápido — Atualização mensal

## Quando NÃO rodar
- **Empenhos e pagamentos, entre 20 de dezembro e o fim de janeiro:** a contabilidade do Estado está em encerramento/reabertura, e a primeira carga deles no ano é no fim de janeiro. Os contratos podem ser carregados nesse período, sem `--baixar-docs` nem `--docs-manifesto`. De 20/12 a 15/01 o comando continua pedindo confirmação.
- **Com outra execução em andamento:** a trava local (`.trava`) e a trava do banco impedem duas cargas simultâneas.
- **Se o portal retornar 401, 403, 429, 444 ou verificação humana:** o comando para imediatamente sem nova tentativa. Não insista no mesmo dia.
- **Nunca rode `dbt seed` em base real:** a trava `PERMITE_SEED_CONTRATOS` impede sobrescrita de `raw.contratos`.

## Duas conexões, com nomes próprios
| Variáveis | Servidor | Quem usa |
|---|---|---|
| `LOCAL_POSTGRES_HOST`, `_PORT`, `_USER`, `_PASSWORD`, `_DB` | o desta estação | `preparar`, teste do backup e tudo que roda sem `--producao` |
| `POSTGRES_HOST`, `_PORT`, `_USER`, `_PASSWORD`, `_DB` | o destino | só `aplicar`, `desfazer`, `registrar-conferencia` e `decidir-unidade` com `--producao` |

- Senha vai sempre em variável de ambiente, nunca em argumento.
- O comando compara os dois servidores pelo identificador do Postgres, e não pelo nome: um túnel faz o destino atender em `localhost`. Se for o mesmo servidor, ou se não der para conferir, ele para sem gravar.
- Se `POSTGRES_HOST` estiver definido, o destino precisa estar ao alcance também no `preparar`. Para trabalhar só na estação, remova a variável.
- O usuário local precisa poder criar bancos (o teste do backup usa um temporário).

## Como rodar (ordem completa)
1. Configure:
   - a pasta raiz, fora de qualquer repositório git e com permissão `0700` (`export ATUALIZACAO_RAIZ=<pasta>`);
   - o comando do dbt (`export ATUALIZACAO_DBT_CMD=<script>`). Ele recebe `DBT_ALVO` (`local` ou `producao`), `DBT_DB`, `DBT_SCHEMA_SUFFIX`, `DBT_ACAO` e as `POSTGRES_*` do banco daquele passo. O código do dbt tem de ser o mesmo nos dois alvos, ou os totais não batem;
   - se quiser que o disco seja medido sozinho, `export ATUALIZACAO_DISCO_CMD=<script>`. Ele recebe `DISCO_ALVO` (`local` ou `producao`) e imprime só os bytes livres. Sem ele, o comando pergunta.
2. **Faça duas cópias locais novas, do mesmo backup, a cada tentativa** (uma é a origem, só lida; a outra é a de trabalho). O backup precisa ser posterior à última gravação no destino, ou o `aplicar` acusa que o banco mudou. O `preparar` recusa uma cópia de trabalho diferente da origem. O que já foi baixado no dia é aproveitado.
3. **Preparar (sempre em cópia local — nunca grava na origem):** baixa/valida o CSV, lê fichas dos originais trocados (`--ler-fichas`) e classificação dos meses novos (`--classificar`), grava na cópia local, roda `dbt run` + `dbt test` e gera o resumo real + CSVs de detalhe sem PII na pasta `AAAA-MM-DD/`:
   ```bash
   ingest preparar --raiz "$ATUALIZACAO_RAIZ" --origem-db <copia_origem_local> --copia-db <copia_trabalho_local> \
     --dbt-cmd "$ATUALIZACAO_DBT_CMD" --base "$PORTAL_API_BASE" --classificar --ler-fichas
   ```
   (Para usar um CSV já baixado, passe `--csv <arquivo> --data-download AAAA-MM-DD --periodo-ate AAAA-MM-DD`; para documentos, `--docs-manifesto <manifesto.json>` ou `--baixar-docs`.)
4. Leia `AAAA-MM-DD/resumo.txt` inteiro e os CSVs de detalhe (`detalhes-originais.csv`, `detalhes-regras.csv`, `detalhes-reconferir.csv`, `detalhes-duvidas.csv`, `detalhes-unidades.csv`). O `pedidos-portal.jsonl` traz cada pedido feito ao portal, com hora, endereço e resultado, o que foi reaproveitado sem pedido e um retrato do arquivo de contratos novo e do anterior. Se aceitar decisões interativas (fichas fechadas, destaques ou unidades sucessoras), o `preparar` reexecuta o dbt na cópia e mostra o resumo atualizado antes de salvar o manifesto.
5. **Aplicar (após revisar o resumo):** confere os hashes dos arquivos e a impressão digital do banco de destino, exibe o resumo e exige `sim` exato (qualquer outra resposta ou Enter vazio cancela sem gravar). Faz backup testado (`pg_dump` + SHA-256 + restauração em banco temporário local), guarda `raw.*`/`control.*`, grava os dados, roda `dbt run`/`test` nos esquemas `*_novo`, confere os totais no centavo (total, por ano e pago), faz a troca atômica e testa o site:
   ```bash
   # ensaio em uma cópia local
   ingest aplicar --pasta "$ATUALIZACAO_RAIZ/AAAA-MM-DD" --destino-db <copia_local> --pular-site
   # produção: papel de leitura e site são obrigatórios
   ingest aplicar --pasta "$ATUALIZACAO_RAIZ/AAAA-MM-DD" --producao --papel-leitura <papel_da_api> --site-url <url>
   ```
   Uma execução vale para um destino só: depois de um ensaio, rode o `preparar` de novo para a produção.
   **Espera do site:** os números antigos podem aparecer por até 11 minutos: a página inicial guarda por 5 minutos uma data que já podia estar guardada havia quase 5, e a resposta vale mais 1 minuto fora da API. O comando avisa e pergunta de novo uma vez por minuto, por até 12 minutos. Só aprova depois de 3 respostas certas seguidas, com 20 segundos entre elas; uma resposta antiga zera a contagem, porque cada cópia da API tem a própria memória. Se ainda assim divergirem, espere mais um pouco e **repita o mesmo `aplicar`**: a atualização já está aplicada, e ele só confere o site de novo. O `desfazer` é a segunda opção. Se o site recusar o pedido (403, 429 ou 444), ele para na hora.
6. **Atalho em um comando:** `ingest atualizar-mensal` executa `preparar` e `aplicar` em sequência com as mesmas opções (`--so-resumo` para no `preparar`). Com `--producao`, ele confere o destino e o papel de leitura antes de baixar qualquer coisa.

## O que olhar no resumo
- **CONFIRA PRIMEIRO (topo):**
  - Sistema vazio (ex.: SICOP sem obras) — a data dele não avança e os dados anteriores ficam.
  - Ano fechado que mudou ou total do site que caiu.
  - Colunas novas no CSV (não bloqueiam, mas merecem inspeção).
  - Contratos com valor original trocado pela fonte (o valor anterior é mantido automaticamente e a conta da ficha aparece logo abaixo).
  - Contratos com outra gestão (`cdgestao`), listas conferidas que mudaram (`reconferir`) e cadastros tardios novos sem data de alteração.
  - Novo destaque da página inicial sem conferência — use `ingest registrar-conferencia --tipo <tipo> ... --texto <txt> --fonte <fonte>` para aprovar sem mudar código. Sem `--producao`, o registro vai para a cópia local; em produção, faça-o antes do backup que dá origem às cópias.
  - Pares candidatos de unidades sucessoras com 3+ contratos em comum (o resumo traz a quantidade; a lista fica em `detalhes-unidades.csv`) — responda no `preparar` ou use `ingest decidir-unidade --origem <ug1> --destino <ug2> --decisao sim|nao|depois`.

## Como desfazer
Um único comando inspeciona a última execução, avisa se houver conferências aceitas depois dela, exige `sim` exato e reverte em **uma única transação** esquemas (`staging`, `intermediate`, `marts`), tabelas brutas (`raw.*`, `control.*`), datas dos sistemas e o acervo local:
```bash
ingest desfazer --producao --papel-leitura <papel_da_api> --acervo "$ATUALIZACAO_RAIZ/acervo"
```
O plano diz se o alvo é a produção ou uma cópia local (sem `--producao`, com `--destino-db <copia>`). A volta também remove as tabelas que a atualização tenha criado.

**Se o processo parar no meio** (queda de luz, conexão perdida), rode o mesmo `aplicar` de novo. Ele segue do ponto em que parou ou, se a gravação ficou pela metade, pede que você rode o `desfazer` antes.

Se os esquemas `*_anterior` não existirem mais, restaure a partir do arquivo `backup-antes.dump` validado na pasta da execução.
