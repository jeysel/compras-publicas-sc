# Compras Públicas SC — Pipeline Analítico & Painel de Transparência

[![Painel ao vivo](https://img.shields.io/badge/Painel-contratos--sc.jeysel.dev-2563EB?style=flat-square)](https://contratos-sc.jeysel.dev)
[![dbt Docs](https://img.shields.io/badge/dbt%20Docs-Linhagem%20%26%20Cat%C3%A1logo-FF694B?style=flat-square)](https://jeysel.github.io/compras-publicas-sc/)
[![CI](https://img.shields.io/github/actions/workflow/status/jeysel/compras-publicas-sc/build-and-push.yml?branch=main&style=flat-square&label=CI)](https://github.com/jeysel/compras-publicas-sc/actions/workflows/build-and-push.yml)
[![Licença: MIT](https://img.shields.io/badge/License-MIT-10B981?style=flat-square)](LICENSE)

Projeto end-to-end de **Analytics Engineering** que ingere dados abertos de contratos públicos do Estado de Santa Catarina ([dados.sc.gov.br](https://dados.sc.gov.br/dataset/contratos)), modela a camada analítica no **PostgreSQL** com **dbt** e disponibiliza um painel interativo de transparência em **Go (chi + Huma v2 + pgx/v5 + sqlc) + TypeScript**.

- **Aplicação em produção:** [contratos-sc.jeysel.dev](https://contratos-sc.jeysel.dev)
- **Catálogo & Linhagem dbt:** [jeysel.github.io/compras-publicas-sc](https://jeysel.github.io/compras-publicas-sc/)
- **Fontes:** [Portal da Transparência de SC](https://www.transparencia.sc.gov.br/): contratos do SIGEF e obras do SICOP ([dataset contratos](https://dados.sc.gov.br/dataset/contratos)), documentos de empenho e de pagamento desde 2016, classificação oficial de cada contrato e, em casos conferidos, a ficha e o contrato assinado
- **Quem faz:** [Jeysel](https://github.com/jeysel) especifica, decide e revisa; agentes de IA implementam
- **Cobertura:** contratos assinados a partir de **2016** ([spec 034](docs/specs/034-fronteira-cobertura-temporal-2016/spec.md))

![Página inicial do Contratos SC](docs/images/home-compras-publicas.png)

---

## Arquitetura e Linhagem de Dados

```mermaid
flowchart LR
    PORTAL["Portal da Transparência SC<br/>(CSV de contratos)"] -->|"HEAD ETag + retry/timeout<br/>CLI Go (ingest) + quarentena"| RAW[("PostgreSQL<br/>raw.contratos")]
    RAW --> STG["dbt: staging<br/>stg_contratos (corte 2016+, flags)<br/>stg_dim_datas (date_spine)"]
    STG --> INT["dbt: intermediate<br/>regras de negócio, macros<br/>e agregações por dimensão"]
    INT --> DIMS[("marts: dims & facts<br/>dim_orgaos · dim_fornecedores<br/>dim_modalidades · dim_ramos<br/>dim_datas · fct_contratos<br/>fct_aditivos · fct_contratos_ramo")]
    INT --> MARTS[("marts: analíticos<br/>mart_contratos_temporal<br/>mart_escalada_custo<br/>mart_concentracao_fornecedor<br/>mart_diversidade_vencedores")]
    INT --> SITE[("marts: tabelas do site<br/>mart_contrato · mart_ano · mart_orgao<br/>mart_fornecedor · mart_home<br/>mart_conferencia · mart_corte")]
    DIMS --> API["Go 1.26 (chi + Huma v2 + html/template)<br/>/api/v1/* (pgx/v5 + sqlc + cache TTL)"]
    MARTS -->|"endpoints antigos"| API
    SITE --> API
    WEB["Vite + TypeScript<br/>sem framework"] -->|"embed.FS embutido<br/>imagem distroless"| API
    API --> K3S["k3s + Argo CD (GitOps)<br/>contratos-sc.jeysel.dev"]
```

| Camada | Tecnologia | Responsabilidade |
|---|---|---|
| **Ingestão** | Go 1.26 (`ingest/`, `pgx.CopyFrom`) + Bash/dbt | CLI estático com validação tolerante de schema, reparo de aspas fora de RFC 4180 e upsert transacional. A atualização dos dados usa `preparar`, `aplicar` e `desfazer` ([como funciona](#como-atualizar-os-dados)); `upsert` e `gen-seed` servem ao ambiente local |
| **Warehouse** | PostgreSQL 16 (prod/CI) · 17 (dev local) | Schemas isolados (`raw`, `staging`, `intermediate`, `marts`, `control`) com índices nos marts |
| **Transformação & Qualidade** | dbt-core 1.12 (`dbt-postgres` 1.11) + `sqlfluff` | Modelagem em camadas, macros reutilizáveis (`normalizar_modalidade`, `classificar_ramo_atividade`), `vars` de outliers e testes genéricos/singulares |
| **Serving & Frontend** | Go 1.26 (`chi` + `Huma v2` + `pgx/v5` + `sqlc` + `html/template`) + Vite/TS | Binário único em imagem `distroless/static` ([medições](#medições-da-migração-para-go)) com `embed.FS`, quatro páginas de dados, OpenAPI 3.1 automático, CSV em transmissão linha a linha e cache TTL com consultas agrupadas |
| **CI/CD & Deploy** | GitHub Actions + GHCR + GitHub Pages + k3s + Argo CD | `dbt build`, `sqlfluff`, `go test -race` (unitários + integração em Postgres 16 real), build TS/Vite, smoke test e publicação de `dbt docs` |

---

## Modelagem dbt & Qualidade de Dados

O núcleo analítico vive em [`dbt/`](dbt/), seguindo a arquitetura `staging → intermediate → marts`:

| Modelo | Camada | Materialização | Granularidade | Destaques |
|---|---|---|---|---|
| `stg_contratos` | Staging | `view` | 1 linha por contrato (`>= 2016`) | Tipagem, corte de cobertura oficial (2016+) e flags `fl_aditivo_inconsistente` e `fl_valor_suspeito` (parametrizada via `vars`) |
| `stg_dim_datas` | Staging | `view` | 1 linha por dia (2015–2030) | Gerado via `dbt_utils.date_spine` (sem dependência de stored procedure) |
| `int_*` (10 modelos) | Intermediate | `view` | Por órgão, fornecedor, modalidade, ramo, processo e ano/mês | Macros compartilhadas (`normalizar_modalidade`, `classificar_ramo_atividade`) e proteção de agregações monetárias contra outliers |
| `dim_orgaos` · `dim_fornecedores` · `dim_modalidades` · `dim_ramos` · `dim_datas` | Mart | `table` | 1 linha por entidade | Rankings, portes, perfis de contratação e calendário em português |
| `fct_contratos` · `fct_aditivos` · `fct_contratos_ramo` | Mart | `table` | 1 linha por contrato | Fatos enriquecidas com dimensões e índices PostgreSQL para filtros da API |
| `mart_contratos_temporal` | Mart | `table` | `(tp_recorte, ano, mês, órgão/modalidade)` | Série mensal com variação YoY (guard contra buraco de ano) e média móvel de 3 anos via `RANGE` |
| `mart_escalada_custo` | Mart | `table` | `(cod_unidade_gestora, nu_contrato)` | Métrica oficial `vl_variacao = vl_atual - vl_original` + flags de qualidade expostas como contexto |
| `mart_concentracao_fornecedor` | Mart | `table` | `(cod_unidade_gestora, id_contratado, ano_assinatura)` | Concentração de mercado por órgão e no estado, indexada para reagregação por intervalo de anos |
| `mart_contrato` | Mart | `table` | `(cod_unidade_gestora, nu_contrato)` | Uma linha por registro, com `fl_conta_no_total` como única porta para somas, médias e rankings e o motivo de quem fica fora |
| `mart_ano` · `mart_orgao(_ano)` · `mart_fornecedor(_ano)` · `mart_home` · `mart_conferencia` · `mart_corte` | Mart | `table` | Por ano, órgão, empresa e bloco da página inicial | Números prontos do site, corte por sistema de origem e conferência dos destaques ([spec 051](docs/specs/051-modelo-dados-site-novo/spec.md)) |
| `mart_diversidade_vencedores` | Mart | `table` | `(cod_unidade_gestora, nu_processo)` | Concorrência efetiva (fornecedores distintos por processo), excluindo `nu_processo` placeholder |

### Testes e Governança
- **Execução em ordem de DAG (`dbt build`):** falhas em `staging` interrompem o pipeline antes de materializar os `marts`.
- **Testes genéricos:** `not_null`, `unique`, `accepted_values` e `dbt_utils.unique_combination_of_columns` nas chaves compostas dos marts.
- **Testes singulares ([`dbt/tests/`](dbt/tests/)):** cobertura oficial `>= 2016` (`assert_stg_contratos_cobertura_oficial`), integridade de grão de processos (`assert_int_processos_grao_bate`), guard de `LAG()` sem buraco de ano (`assert_mart_contratos_temporal_lag_sem_buraco`), consistência entre recortes temporais e validação de variação de custo/diversidade.
- **Privilégio mínimo:** recomenda-se usar credenciais separadas no PostgreSQL entre o pipeline dbt (escrita nos schemas `raw`/`staging`/`intermediate`/`marts`) e a API Go (`SELECT` apenas no schema `marts`).

---

## Valores: assinatura, empenhado e pago

| Medida | O que é | Como o site usa |
|---|---|---|
| **Valor na assinatura** | O valor do contrato no dia em que foi assinado | É o que entra nas somas, no ano da assinatura |
| **Valor atualizado** | O valor depois de prorrogações, reajustes e acréscimos | Aparece na página do contrato, com a diferença |
| **Empenhado** | O dinheiro reservado no orçamento de cada ano | Aparece ano a ano e nunca é somado entre anos |
| **Pago** | O dinheiro que saiu, menos os estornos | Aparece por ano no contrato, na empresa e no órgão |

- **Original que já inclui alterações:** em alguns contratos, a fonte publica como original um número que já soma aditivos e renovações. Nesses casos, a ficha oficial é lida e a conta é refeita: valor atualizado menos alterações. A troca só vale se a conta fechar no centavo ou se o contrato assinado trouxer o total. Na dúvida, fica o valor publicado, com aviso ([spec 058](docs/specs/058-valor-na-assinatura/spec.md)).
- **Equivalente a 12 meses:** um contrato de 5 anos conta inteiro no ano da assinatura. Para comparar anos, o site também mostra quanto os contratos de bens e serviços representam em 12 meses. É uma conta do site, não um dado oficial.
- **Empenhado e pago:** cada documento é ligado ao contrato pela unidade gestora e pelo número ([spec 055](docs/specs/055-empenhado-e-pago-por-contrato/spec.md)).
- **Assinado e pago por ano:** a página da empresa e a do órgão mostram os dois valores lado a lado. O assinado conta inteiro no ano da assinatura; o pago conta no ano em que o dinheiro saiu. Por isso, um ano pode ter pagamento sem contrato novo ([spec 059](docs/specs/059-assinado-e-pago-por-ano/spec.md)).

---

## Principais Decisões de Engenharia

| Decisão | Motivação | Referência |
|---|---|---|
| **Leitura robusta do CSV** | O CSV real do portal contém aspas escapadas fora de RFC 4180 e quebras de linha dentro de campos; o `ingest upsert` (Go) exige as 51 colunas, repara o que é recuperável e aborta sem gravar se alguma linha for inválida | [Spec 017](docs/specs/017-validacao-schema-tolerante/spec.md) · [Spec 019](docs/specs/019-processamento-robusto-do-CSV-real/spec.md) |
| **Detecção de outliers extremos (`fl_valor_suspeito`)** | Corrige distorções de ~R$ 32,5 bi causadas por erros de digitação na fonte sem apagar registros de `raw` | [Spec 021](docs/specs/021-levantamento-outliers-valor-extremo/spec.md) |
| **Migração Evidence.dev → serving dinâmico + Vite/ECharts** | Substitui build estático por serving layer dinâmico (inicialmente FastAPI, hoje Go — ver ADR-002) com filtros de ano e cache-busting via manifest Vite | [Spec 012](docs/specs/012-eixo-frontend-biblioteca-grafico/spec.md) · [Spec 022](docs/specs/022-deploy-fastapi-frontend-k3s/spec.md) · [Spec 027](docs/specs/027-cache-busting-vite-static/spec.md) |
| **Grão anual em `mart_concentracao_fornecedor`** | Permite filtro de intervalo `ano_inicio`/`ano_fim` com recálculo exato de ranking e participação no SQL | [Spec 024](docs/specs/024-dedup-topn-sql-concentracao-fornecedor/spec.md) · [Spec 029](docs/specs/029-filtro-ano-marts-sem-coluna-ano/spec.md) |
| **Fronteira de cobertura temporal (2016+)** | Corta a cauda pré-2016 (esparsa e não auditada) em um ponto único em `stg_contratos`, preservando `raw.contratos` intacta | [Spec 034](docs/specs/034-fronteira-cobertura-temporal-2016/spec.md) |
| **Suíte de integração contra Postgres real no CI** | Garante que dbt (`seed` + `build` + testes), ingestão e API (`go test -race -tags=integration`) validam o contrato completo sem mocks | [Spec 033](docs/specs/033-suite-testes-automatizada/spec.md) |
| **Consolidação 13 → 7 páginas + agregação SQL server-side** | Unifica gráficos/tabelas por domínio (com redirects `308`), reduz payload de ~15 MB para ~1 KB, troca pizza por barra empilhada 100% e adiciona exportação CSV | [ADR-001](docs/adr/001-consolidacao-dashboard-dataviz-e-agregacao-sql.md) |
| **7 → 4 páginas por pergunta, sistema visual próprio e valor na assinatura** | Cada página responde uma pergunta, os números têm uma medida só e o site não baixa biblioteca de gráficos | [ADR-003](docs/adr/003-site-por-pergunta-e-sistema-visual-proprio.md) · [Spec 052](docs/specs/052-site-por-pergunta/spec.md) |
| **Atualização incremental via upsert do Portal (`upsert_csv.py` → `ingest/` Go)** | Substitui o antigo endpoint CKAN (descontinuado em 404) por upsert idempotente `(cdunidadegestora, nucontrato)` com `pgx.CopyFrom` | [Spec 039](docs/specs/039-estrategia-atualizacao-dados-portal/spec.md) · [Spec 046](docs/specs/046-cli-ingestao-go/spec.md) |
| **Migração da API e da ingestão de Python para Go 1.26 (`distroless/static`)** | Eficiência: menor uso de recursos (memória e imagem), binário compilado estático, menor superfície de ataque (distroless sem shell, non-root, `readOnlyRootFilesystem`) e mais vazão por CPU, mantendo o contrato OpenAPI 3.1 (`Huma v2`) e SQL explícito (`sqlc` + `pgx/v5`). Resultados em [Medições da migração para Go](#medições-da-migração-para-go) | [Spec 046](docs/specs/046-cli-ingestao-go/spec.md) · [Spec 047](docs/specs/047-serving-api-go/spec.md) · [ADR-002](docs/adr/002-migracao-serving-api-fastapi-para-go.md) |

### Medições da migração para Go

API em Python/FastAPI → API em Go, medidas em 12/12/2026:

- **Imagem da API:** 261,4 MB → 19,4 MB descomprimida; 89,8 MB → 6,8 MB no registry (imagens publicadas no GHCR).
- **Memória ociosa:** 46,4 MiB → 3,7 MiB (local, 30 s após subir, 1 CPU, limite de 512 MiB).
- **Pico de memória:** 104 MiB → 44 MiB sob a mesma carga local (5 endpoints, 20 conexões, 1 CPU).
- **Vazão de `escalada-custo` com 5.000 linhas:** 31 → 55 requisições/s, com p95 de 671 ms → 497 ms (carga local, 1 CPU).
- **Em produção (só a versão Go):** sem carga gerada, cada réplica usou 25 MiB durante 10 minutos (medido em `91c2bfb`; produção em `7ee6d80` difere apenas em caminho de módulo Go, links e comentários).

---

## Páginas

| Página | Pergunta |
|---|---|
| **Início** (`/`) | Quanto o Estado contratou este ano? Comparação com o mesmo período do ano anterior, um bloco por contrato de R$ 10 milhões ou mais, três destaques conferidos na fonte indicada, evolução anual e órgãos que mais contratam |
| **Órgãos** (`/orgaos`, `/orgaos/{slug}`) | Quem compra? Total, contrato típico e maior contrato por ano, com a página de cada órgão |
| **Fornecedores** (`/fornecedores`, `/fornecedores/{raiz}`) | Quem fornece? Empresas com matriz e filiais somadas pela raiz do CNPJ. Pessoas físicas não aparecem |
| **Contratos** (`/contratos`, `/contratos/{ug}/{slug}`) | O que foi contratado e o que mudou? Busca, filtros na URL, aumentos, reduções e a página de cada contrato, com o empenhado e o pago por ano |
| **Como foi feito** (`/como-foi-feito`) | Do requisito à tela |
| **Metodologia** (`/metodologia`) | De onde vêm os números, o que sai da conta e o que os dados não permitem concluir |

As listas têm **exportação CSV**. A medida oficial é o valor na assinatura; no ano em curso, cada sistema de origem conta até a sua própria data. Os endereços antigos redirecionam (`308`) direto ao destino final.

---

## Estrutura do Repositório

```text
compras-publicas-sc/
├── .github/workflows/       # CI/CD — dbt build, sqlfluff, go test -race (ingest + API), build web, GHCR e dbt docs
├── .gitattributes           # Linguist overrides (SQL detectável; docs/seeds/static ignorados)
├── postgres/                # Imagem PostgreSQL 17 local
├── dbt/
│   ├── models/              # staging/, intermediate/, marts/ + schemas YAML
│   ├── macros/              # generate_schema_name, normalizar_modalidade, classificar_ramo_atividade, identificador_pessoal
│   ├── seeds/               # Destino do seed fictício (gerado por `ingest gen-seed`, não versionado)
│   ├── tests/               # Asserts SQL (invariantes de negócio e cobertura)
│   └── scripts/             # Teste da trava do seed
├── ingest/                  # CLI Go 1.26 estático (preparar · aplicar · desfazer · upsert · gen-seed)
├── api/                     # Serving API Go 1.26 (chi + Huma v2 + sqlc + html/template + embed.FS)
├── web/                     # Frontend Vite + TypeScript (embutido em api/webembed/static)
├── deploy/k8s/              # Deployment/Service/NetworkPolicy + overlays staging/production
└── docs/                    # Specs SDD (docs/specs/), steering (docs/steering/) e constitution
```

---

## Como Executar Localmente

### Pré-requisitos
- Docker (Desktop ou Engine)
- Node.js 22+ (apenas para iterar no frontend com `npm run dev`)
- Git

### Setup rápido (Docker Compose)
```bash
# 1. Clone e ative os githooks locais (bloqueiam dado operacional sensível em docs)
git clone https://github.com/jeysel/compras-publicas-sc.git
cd compras-publicas-sc
git config core.hooksPath .githooks

# 2. Variáveis de ambiente
cp .env.example .env

# 3. Sobe o PostgreSQL 17
docker compose up postgres -d

# 4. Gera os dados fictícios de teste (o repositório não versiona dado de contrato)
docker compose --profile ingest-dev run --rm ingest-dev \
  go run ./cmd/ingest gen-seed /usr/app/dbt/seeds/contratos.csv

# 5. Pipeline dbt (deps → seed → modelos e testes)
docker compose run --rm dbt deps
docker compose run --rm dbt seed --select contratos --full-refresh
docker compose run --rm dbt build --exclude-resource-type seed

# 6. Sobe a API + frontend (buildado dentro da imagem)
docker compose --profile api up api -d --build
# → http://localhost:8000        (páginas)
# → http://localhost:8000/docs   (OpenAPI)
```

`dbt seed` e `dbt build` recarregam `raw.contratos` com os dados fictícios. Por isso só rodam com `PERMITE_SEED_CONTRATOS=1`, já definida no compose e no CI. Em base com dados reais, use `dbt run` e `dbt test`.

Para trabalhar com dados reais **no ambiente local**, exporte o CSV do [Portal da Transparência](https://transparencia.sc.gov.br/contratos) e carregue com `ingest upsert` ([spec 039](docs/specs/039-estrategia-atualizacao-dados-portal/spec.md)). Para atualizar um site publicado, não use o `upsert`: siga [Como atualizar os dados](#como-atualizar-os-dados).

### Testes Automatizados (Docker-first)
```bash
# Testes unitários e de integração do CLI de ingestão em Go (sem instalar Go no host)
docker compose --profile ingest-dev run --rm ingest-dev go test -v -race ./...
docker compose --profile ingest-dev run --rm ingest-dev go test -v -race -p 1 -tags=integration ./internal/sink ./internal/mensal

# Testes do comando de atualização: rodam fora do contêiner, com Go, pg_dump e pg_restore 17 ou mais novos,
# a base fictícia do passo 5 e um segundo Postgres, que faz o papel do destino
docker run -d --name cp-teste-destino -p 127.0.0.1:5434:5432 -e POSTGRES_USER=cp_user -e POSTGRES_PASSWORD=cp_pass postgres:17
(cd ingest && TESTE_DESTINO_PORT=5434 go test -v -race -tags=integration ./cmd/ingest)
docker rm -f -v cp-teste-destino

# Testes unitários e de integração da API em Go (requer Postgres populado via dbt seed/build)
docker compose --profile api-dev run --rm api-dev go test -v -race -tags=integration ./...
```

### Iterar no frontend
```bash
cd web
npm ci --legacy-peer-deps
npm run dev        # Vite dev server consumindo a API em localhost:8000
npm test           # testes unitários (node --test)
npm run build      # tsc + vite build → api/webembed/static (embutido via embed.FS)
```

### Documentação do dbt e PgAdmin (opcionais)
```bash
docker compose run --rm dbt docs generate
docker compose run --rm -p 8080:8080 dbt docs serve --host 0.0.0.0 --port 8080

docker compose up pgadmin -d   # http://localhost:8080
```

---

## Como atualizar os dados

Este é um resumo. O detalhe de cada opção está no [guia da atualização mensal](docs/guia-atualizacao-mensal.md).

### De onde vêm os dados e quando mudam

O portal do Estado atualiza os contratos de madrugada. Este projeto não copia isso sozinho: a atualização é manual, e uma pessoa lê o resumo do que mudou antes de publicar. A rotina roda sem IA: são só os comandos abaixo.

| O que o portal fornece | Quando é lido | Entra sozinho? |
|---|---|---|
| **Contratos**: um arquivo com todos, de 2013 em diante | no começo do `preparar` | Sim |
| **Classificação oficial**, usada para o ramo de atividade | depois dos contratos, só nos meses com contrato novo | Com `--classificar` |
| **Ficha do contrato**, para conferir o valor na assinatura | só nos contratos em que a fonte trocou o valor original | Com `--ler-fichas` |
| **Empenhos e pagamentos**: um arquivo de cada por mês | depois da classificação | Só a pedido, com `--baixar-docs` |

O site usa o **empenho**, que reserva o dinheiro, e o **pagamento**, que é o dinheiro que saiu. A **liquidação**, que confirma a entrega, não é usada ([spec 055](docs/specs/055-empenhado-e-pago-por-contrato/spec.md)).

### O caminho da carga

```mermaid
flowchart TD
    A["Baixar e validar o arquivo"] --> B["Gravar em uma cópia local"]
    B --> C["dbt e testes na cópia"]
    C --> D["Resumo do que muda"]
    D --> E{"Aprovado?"}
    E -->|"não"| F["Nada é gravado"]
    E -->|"sim"| G["Backup testado"]
    G --> H["Gravar no destino"]
    H --> I["dbt em esquemas novos"]
    I --> J["Conferir os totais com o resumo"]
    J --> K["Trocar os esquemas"]
    K --> L["Conferir o site"]
```

### Antes de começar

- **Postgres local** com um usuário que possa criar bancos, na mesma versão principal do destino.
- **`pg_dump` e `pg_restore`** dessa versão ou de uma mais nova.
- **dbt na mesma versão do destino**, com o mesmo código de `dbt/`. Se forem diferentes, os totais não batem e a carga para.
- **Go 1.26**, para compilar o `ingest`. A pasta `$(go env GOPATH)/bin` precisa estar no `PATH`.
- **Uma pasta fora do repositório**, com permissão `0700`, para os arquivos de cada execução.
- **Duas conexões:** `LOCAL_POSTGRES_*` é o Postgres da sua máquina; `POSTGRES_*` é o destino. O comando recusa se as duas chegarem ao mesmo servidor.

Na raiz do repositório, troque o que está entre `<` e `>`:

```bash
(cd ingest && go install ./cmd/ingest)
(cd dbt && dbt deps)

export LOCAL_POSTGRES_HOST=localhost LOCAL_POSTGRES_PORT=5432
export LOCAL_POSTGRES_USER='<usuario_local>' LOCAL_POSTGRES_PASSWORD='<senha_local>'

export POSTGRES_HOST='<servidor>' POSTGRES_PORT=5432 POSTGRES_DB='<banco>'
export POSTGRES_USER='<usuario>' POSTGRES_PASSWORD='<senha>'

export PORTAL_API_BASE='<url_da_api_do_portal>'
export ATUALIZACAO_RAIZ='<pasta>'
install -d -m 700 "$ATUALIZACAO_RAIZ"

# O ingest informa o banco e a ação (run ou test) de cada passo
export DBT_PROFILES_DIR="$PWD/dbt"
export ATUALIZACAO_DBT_CMD="cd '$PWD/dbt' && dbt \"\$DBT_ACAO\""
```

### Passo a passo

**1. Faça o backup do destino e restaure em duas cópias locais.** Uma é a origem, só lida. A outra é a de trabalho. Faça cópias novas a cada tentativa.

```bash
PGPASSWORD="$POSTGRES_PASSWORD" pg_dump -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" \
  -d "$POSTGRES_DB" -Fc -f "$ATUALIZACAO_RAIZ/base.dump"

(
  export PGHOST="$LOCAL_POSTGRES_HOST" PGPORT="$LOCAL_POSTGRES_PORT"
  export PGUSER="$LOCAL_POSTGRES_USER" PGPASSWORD="$LOCAL_POSTGRES_PASSWORD"
  createdb '<copia_origem>'
  pg_restore --no-owner --no-privileges -d '<copia_origem>' "$ATUALIZACAO_RAIZ/base.dump"
  createdb -T '<copia_origem>' '<copia_trabalho>'
)
```

Com `pg_restore` 17 ou mais novo e servidor 16, aparece um erro sobre `transaction_timeout`. Ele não afeta os dados. Qualquer outro erro precisa ser resolvido antes de seguir.

**2. Prepare a atualização.** Baixa e valida o arquivo, grava na cópia de trabalho, roda o dbt e os testes e monta o resumo. Não grava no destino.

```bash
ingest preparar --origem-db '<copia_origem>' --copia-db '<copia_trabalho>' --classificar --ler-fichas
```

**3. Leia o resumo.** Na pasta `AAAA-MM-DD`, dentro de `ATUALIZACAO_RAIZ`, leia o `resumo.txt` inteiro e os arquivos `detalhes-*.csv`.

Para ver que o arquivo é novo e veio do portal, abra na mesma pasta o `pedidos-portal.jsonl`:

- cada linha `pedido` é uma leitura feita no portal, com hora, endereço e resultado. `HTTP 200` é resposta normal;
- `reaproveitado` é o que já tinha sido baixado no mesmo dia, sem pedido novo;
- as linhas `arquivo` trazem o retrato do CSV `novo` e do `anterior`. Se o `sha256` for diferente, o conteúdo mudou. Se for igual, o portal ainda não publicou nada novo.

**4. Aplique.** O comando mostra o resumo de novo e só segue com `sim`. `<papel_da_api>` é o usuário só de leitura do site, e `<url>` é o endereço do site.

```bash
ingest aplicar --pasta "$ATUALIZACAO_RAIZ/AAAA-MM-DD" --producao --papel-leitura '<papel_da_api>' --site-url '<url>'
```

**5. Confira o site.** O comando já compara os totais e as datas, e espera até 12 minutos pelos números novos. Depois, abra algumas páginas e veja se está tudo certo.

### Se algo der errado

- **Falha antes da troca:** o comando volta tudo sozinho, e o site continua com os dados antigos.
- **Só a conferência do site divergiu:** a atualização já está aplicada. Espere um pouco e repita o mesmo `ingest aplicar`; ele só confere o site.
- **É preciso voltar atrás:** `ingest desfazer` volta a última atualização inteira, também só com `sim`.

```bash
ingest desfazer --producao --papel-leitura '<papel_da_api>' --acervo "$ATUALIZACAO_RAIZ/acervo"
```

### Quando não rodar

- Com outra carga em andamento.
- Se o portal recusar o pedido. O comando para na hora; não tente de novo no mesmo dia.
- Entre 20 de dezembro e o fim de janeiro, carregue só os contratos, sem empenhos e pagamentos: a contabilidade do Estado está em encerramento. Nesse período, o comando pede confirmação.

---

## Metodologia de Trabalho

Jeysel escreve os requisitos, toma as decisões e aprova cada publicação. Agentes de IA escrevem o código, os testes e a documentação, e o que entra em produção passa pela revisão de Jeysel.

O repositório segue metodologia SDD (*spec-driven*): decisões de arquitetura, requisitos e mudanças de comportamento ficam registradas em [`docs/specs/`](docs/specs/) e consolidadas em [`docs/steering/compras-publicas.md`](docs/steering/compras-publicas.md), respeitando as regras de segurança de repositório público em [`docs/memory/constitution.md`](docs/memory/constitution.md).

---

## Autor & Licença

Especificado e revisado por [Jeysel](https://github.com/jeysel), com implementação por agentes de IA, como projeto de portfólio em **Analytics / Data Engineering**.

- Código, modelos dbt, specs e documentação: licença **[MIT](LICENSE)**.
- Dados de contratos: [Portal de Transparência do Estado de Santa Catarina](https://dados.sc.gov.br/), publicados como dados abertos sob os termos do próprio portal.
