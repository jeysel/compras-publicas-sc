# 039 — Estratégia Pública e Repetível de Atualização de Dados (Portal da Transparência SC)

## Tipo

Decisão de arquitetura e procedimento operacional — consolida e substitui o fluxo automático do CKAN (`spec 009`, link `dados.sc.gov.br` removido com `HTTP 404` em dez/2026) e traz para o repositório público uma implementação portátil do upsert manual introduzido na [[030-ingestao-manual-upsert]].

## Status

Implementado (dez/2026).

---

## Contexto

- O endpoint CKAN original (`dados.sc.gov.br/.../contratos.csv`) ficou congelado em set/2025 e passou a retornar **`HTTP 404`** em dez/2026.
- A fonte viva oficial é a consulta pública do Portal da Transparência de Santa Catarina: **`https://transparencia.sc.gov.br/contratos`**.
- Na UI do portal, o botão **`CSV`** exporta sempre o conjunto completo de **51 colunas** (independentemente das colunas visíveis na grade), com:
  - Encoding: **`ISO-8859-1`** (Latin-1)
  - Delimitador: **`;`**
  - Separador decimal: **vírgula `,`** nas 6 colunas monetárias (`vloriginal`, `vlatual`, `vladitado`, `vlgarantia`, `vlpercgarantia`, `vlpercmulta`)
- O filtro de data do portal atua sobre **Início do Contrato** (`dtinicio`), enquanto o modelo analítico do painel agrega por **Data de Assinatura** (`dt_assinatura` / `ano_assinatura`). Um export com filtro `Início do Contrato: 2025–2026` contém também contratos assinados em 2024 (ou anos anteriores) cuja vigência iniciou em 2025/2026.

---

## Estratégia de Atualização

### 1. Extração no Portal (`https://transparencia.sc.gov.br/contratos`)

| Campo do formulário | Valor recomendado (rotina periódica) | Reconciliação anual (opcional) |
|---|---|---|
| **Buscar por** | *(em branco)* — `em Todos os Contratos` | *(em branco)* |
| **Início do Contrato** | `Janeiro / <ano_atual - 1>` até `Dezembro / <ano_atual>` | `Janeiro / 2016` até `Dezembro / <ano_atual>` |
| **Filtrar Por** | *(em branco)* — `Selecione um filtro` | *(em branco)* |
| **Colunas** | Padrão (o export CSV já traz as 51 colunas) | Padrão |
| **Ação** | Clicar em **`CSV`** na barra superior | Clicar em **`CSV`** |

**Por que janela móvel de 2 anos na rotina periódica?**
Captura 100% dos contratos novos do ano corrente, contratos assinados no fim do ano anterior com vigência no ano atual e a grande maioria dos aditivos recentes, mantendo o arquivo leve (~15 MB / ~17 mil linhas). A reconciliação ampla (1× por ano) captura eventuais aditivos tardios em contratos antigos.

### 2. Carga via Upsert Idempotente (`dbt/scripts/upsert_csv.py`)

**Por que `UPSERT` por chave composta e nunca `DELETE + INSERT` por ano?**
- A chave natural validada do projeto é **`(cdunidadegestora, nucontrato)`** ([[003-storage-e-chave-unica]]).
- Um `DELETE WHERE ano IN (2025, 2026)` apagaria contratos válidos fora do recorte de `dtinicio`.
- O `INSERT ... ON CONFLICT (cdunidadegestora, nucontrato) DO UPDATE SET ...` é **atômico, idempotente e preservador de histórico**:
  - Chave nova → **inserida**
  - Chave existente → **atualizada** (refletindo aditivos e correções da fonte)
  - Chave fora do CSV → **preservada intacta**

### 3. Garantias e Etapas do Script (`dbt/scripts/upsert_csv.py`)

1. **Validação estrita de schema:** verifica que o cabeçalho do CSV contém exatamente as **51 colunas** esperadas (comparação case-insensitive, na mesma ordem); aborta sem tocar no banco se houver divergência ou arquivo vazio.
2. **Normalização segura:** lê em `ISO-8859-1` (com fallback configurável), converte vírgula decimal para ponto nas 6 colunas monetárias, transforma campos vazios em `NULL` e repara aspas escapadas fora de RFC 4180 (`\"` → `""`).
3. **Deduplicação intra-arquivo:** quando o mesmo `(cdunidadegestora, nucontrato)` aparecer mais de uma vez no CSV, mantém apenas a última ocorrência (evitando erro `cannot affect row a second time` no `ON CONFLICT`).
4. **Garantia de constraint `UNIQUE`:** cria índice único `ux_raw_contratos_ug_contrato` em `raw.contratos (cdunidadegestora, nucontrato)` caso ainda não exista.
5. **Preview de impacto (`--dry-run` ou confirmação interativa):** carrega em tabela temporária da transação, valida todos os casts de tipo (`numeric`, `integer`, `timestamp`) e exibe exatamente quantas linhas serão **inseridas**, **atualizadas** e **preservadas** antes de efetivar o `COMMIT` (ou aplica direto com `--yes`).
6. **Observabilidade:** grava `atualizado_em = now()` em `control.pipeline_metadata` (`chave = 'contratos_manual_upsert'`).

### 4. Reprocessamento dbt (sem `dbt seed`)

Após o upsert em `raw.contratos`, **nunca** executar `dbt seed` nem `dbt build` (que sobrescreveriam `raw.contratos` com o CSV estático da imagem). Executar apenas:

```bash
dbt run && dbt test
```

---

## Como Executar (Local ou Produção)

### Ambiente local (`docker compose`)
```bash
# 1. Garanta que o Postgres está de pé e raw.contratos existe (setup inicial)
docker compose up postgres -d

# 2. Preview sem gravar (--dry-run)
docker compose run --rm -v /caminho/do/contratos.csv:/tmp/import.csv:ro \
  --entrypoint python3 dbt /usr/app/dbt/scripts/upsert_csv.py /tmp/import.csv --dry-run

# 3. Aplicar o upsert
docker compose run --rm -v /caminho/do/contratos.csv:/tmp/import.csv:ro \
  --entrypoint python3 dbt /usr/app/dbt/scripts/upsert_csv.py /tmp/import.csv --yes

# 4. Reprocessar camadas analíticas e validar testes
docker compose run --rm dbt run
docker compose run --rm dbt test
```

### Ambiente de produção
1. Realizar dump de backup de `raw.contratos` antes de qualquer escrita.
2. Transferir o CSV exportado do portal para o servidor.
3. Executar `upsert_csv.py --dry-run` para revisar a contagem de inserções/atualizações.
4. Executar `upsert_csv.py --yes` seguido de `dbt run && dbt test`.
5. Verificar os KPIs em `/api/v1/kpis-resumo` e checar se surgiram novos outliers extremos (`abs(vl_variacao) > R$ 100 mi`) fora de `fl_valor_suspeito`.

---

## Limitações Conhecidas

- O upsert nunca remove registros: se um contrato for excluído permanentemente na fonte oficial, ele permanece em `raw.contratos` até remoção manual.
- Contratos com data de assinatura anterior a 2016 continuam preservados em `raw.contratos`, mas permanecem fora dos marts pela fronteira oficial de cobertura ([[034-fronteira-cobertura-temporal-2016]]).
