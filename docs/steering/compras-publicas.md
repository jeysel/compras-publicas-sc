# Steering — Compras Públicas SC

Documentação técnica interna do processo SDD para este repositório: o que
`compras-publicas-sc` precisa/espera logicamente do restante do ambiente
(camadas de dado, fluxo de ingestão, arquitetura da API/frontend). Não
descreve detalhe operacional físico (IP, hostname, nome de identity/
credential, nome de outros projetos no cluster, nome de arquivo de script
de infra) — essa fronteira é deliberada e vale mesmo em spec local não
pushada, ver `docs/memory/constitution.md` (regra 1) e a seção "Fronteira
de infra" do `CLAUDE.md` na raiz. Para decisões, incidentes e o estado real
de cada deploy, `CLAUDE.md` é a fonte de verdade; este documento descreve a
arquitetura em regime, não o histórico de como ela chegou lá.

## Fluxo de dados

```
 Portal da Transparência SC (transparencia.sc.gov.br/contratos)
   │  export manual do CSV de 51 colunas (specs 030 e 039)
   ▼
 CLI `ingest upsert` (ingest/, Go)
   │  valida cabeçalho e linhas, normaliza tipos, COPY para tabela
   │  temporária e upsert por (cdunidadegestora, nucontrato)
   ▼
 PostgreSQL, schema raw: contratos
   │  dbt run && dbt test
   ▼
 PostgreSQL, schemas staging e intermediate (views) e marts (tabelas)
   │  pgx/v5 + sqlc (api/internal/db, api/internal/sqlc)
   ▼
 API em Go (api/): rotas /api/v1/* em JSON e páginas em html/template,
 com o frontend de web/ (TypeScript, sem framework) embutido no binário
```

Os modelos de cada camada estão em [Lineage dbt](#lineage-dbt).

`raw.contratos` guarda o histórico completo recebido até hoje (não é janela
recente) — o upsert por `(cdunidadegestora, nucontrato)` é o que permite
reprocessar o CSV inteiro a cada carga sem duplicar linha nem perder
histórico que não está mais no arquivo publicado. Ver
[[030-ingestao-manual-upsert]] para o motivo de ter abandonado o fluxo
automatizado via CKAN que a spec [[009-automacao-da-ingestao]] desenhou
originalmente.

### Fronteira temporal: 2016 é piso, não é o dado real completo

`stg_contratos` corta `ano_assinatura < 2016` antes de qualquer mart
consumir o dado; `GET /api/v1/anos-disponiveis` aplica
`GREATEST(MIN(ano_assinatura), 2016)` como piso adicional no próprio SQL,
redundante com o corte do staging mas deliberado (defesa em profundidade).
O intervalo 1994–2015 existe no `raw.contratos`, mas é cauda
documentada — nunca aparece em KPI, série temporal ou export. Motivo e
decisão completos em [[034-fronteira-cobertura-temporal-2016]].

## Lineage dbt

```
raw.contratos ──► stg_codigo_pessoa_fisica (tabela)
      │                  │
      └──────────► stg_contratos (view, corta ano_assinatura < 2016)
                         │
      ┌──────────────────┼──────────────────────────────────┐
      │                  │                                  │
      ▼                  ▼                                  ▼
int_processos   int_contratos_por_{orgao,fornecedor,modalidade,ramo}   (intermediate, views)
      │                  │
      │     int_concentracao_fornecedor_{estado,por_orgao}
      │     int_contratos_evolucao_{anual,por_modalidade,por_orgao}
      │
      ▼
dim_datas / dim_fornecedores / dim_modalidades / dim_orgaos / dim_ramos
      │
      ▼
fct_contratos ──► fct_aditivos
      │
      └─► fct_contratos_ramo
                │
                ▼
mart_contratos_temporal · mart_concentracao_fornecedor ·
mart_diversidade_vencedores · mart_escalada_custo

control.pipeline_metadata ──► mart_pipeline_metadata
```

Tabelas que o site lê ([[051-modelo-dados-site-novo]], [[052-site-por-pergunta]]). As marts acima ficam
para os endpoints antigos:

```
stg_excecao_valor ──► stg_contratos ──► int_contratos_repetidos ──► int_contratos_grupo
                            │                    │                          │
stg_conferencia_registro ──►├─► int_conferencia_registro ──────────► int_contratos_valor
                            ├─► int_orgaos       │                          │
                            ├─► int_contratos_ramo ◄── stg_contratos_classificacao, stg_classificacao_ramo
control.pipeline_metadata ──┴─► mart_corte       │                          │
                                     │           │                          │
                                     └──► mart_contrato ◄───────────────────┘
                                               │
     mart_ano · mart_orgao · mart_orgao_ano · mart_fornecedor · mart_fornecedor_ano · mart_fornecedor_outro_nome
                                               │
                       mart_conferencia ──► mart_home
```

`mart_pipeline_metadata` espelha a data da última carga para o schema
`marts`, para a API lê-la sem permissão no schema `control`.

`dim_datas` é gerada por `dbt_utils.date_spine` em `stg_dim_datas`
(2015-01-01 a 2030-12-31) — não vem de fonte externa, é um model dbt desde
[[020-dim_datas-como-model-dbt-nao-fonte-externa]]. O período da dimensão
calendário começa antes do piso de 2016 de propósito (spec 020 não é a
mesma decisão que a spec 034 — a dimensão cobre o range, o corte de dado
real é feito em `stg_contratos`).

### O que entra nas somas do site

`mart_contrato.fl_conta_no_total` é a única porta. `motivo_fora` guarda um motivo só
por registro, na ordem da tabela, e é o que a aba "Fora da soma" lista
([[053-fora-da-soma]]). A ata tem filtro próprio e fica com `motivo_fora` nulo.
Fica fora:

| O que sai | Por quê | Onde aparece |
|---|---|---|
| Ata de registro de preços | Compromete o fornecedor, mas não obriga o órgão a comprar; o valor é o máximo que pode ser comprado e está em `vl_limite_ata` | Lista (filtro de tipo) e ficha |
| Registro inativo | A fonte marca no próprio número | Aba, lista e ficha |
| Repetido entre sistemas | A mesma obra está no SICOP, que fica | "Já contado em …" (`nu_contrato_outro_sistema`) |
| Em dobro | O mesmo contrato registrado duas vezes, lido na ficha oficial (`stg_conferencia_registro`); fica o que tem pagamento | "Mesmo contrato registrado duas vezes …" (`nu_contrato_principal`) |
| Valor em conferência | Limiares da spec 021 e a lista conferida em `stg_excecao_valor`, que vale enquanto a fonte publica o que foi conferido | Aba, lista e ficha |
| Teste | Resumo e objeto só com a palavra "teste" | Aba, lista e ficha |
| Em edição | Situação "Em edição" na fonte | Aba, lista e ficha |
| Encerrado sem execução | "Encerrado" ou "Rescindido" com valor atualizado de até `valor_sem_execucao_max` | Aba, lista e ficha |

- As somas usam `vl_conta`: o `vl_original`, salvo no encerrado que passou o saldo
  para outro registro do grupo (valor final), no aberto conferido (empenhado) e no que publica o original já com
  alterações (valor na assinatura, conferido na ficha). `origem_valor` diz qual. O ano é sempre o da assinatura. `vl_diferenca` diz quanto
  o valor do próprio registro mudou desde a assinatura.
- O ano corrente para em `mart_corte.dt_corte`, a menor data de carga entre SIGEF
  e SICOP, e é comparado com o mesmo período do ano anterior. O contrato assinado
  depois dela está na lista (`fl_depois_do_corte`) e não nas somas.
- O grupo de renovações é uma aproximação: sem documento ou edital comparável, o
  saldo pode ser contado duas vezes. A página de metodologia diz isso.

### Ramo de atividade

O ramo vem do código da classificação oficial, pela tabela `stg_classificacao_ramo`
([[056-ramo-pela-classificacao-oficial]]). Se o código é amplo, o texto do contrato pode escolher
outro ramo da lista daquele código. Sem código, vale o texto. Obra do SICOP é sempre "Obras e
construção". `mart_contrato.origem_ramo` diz o que definiu o ramo. Código que não está na tabela
não derruba a carga: o contrato usa o texto até o código entrar nela.

## Schemas Postgres em produção

| Schema | Origem | Conteúdo |
|--------|--------|----------|
| `raw` | upsert manual (`ingest upsert`); no CI e no ambiente local, seed fictício | `contratos` — histórico completo recebido até hoje, incluindo a cauda pré-2016 não exposta; `contratos_classificacao` — código da classificação oficial de cada contrato do SIGEF, gravado por `ingest carregar-classificacao` ([[056-ramo-pela-classificacao-oficial]]) |
| `staging` | dbt (view) | `stg_contratos` (corta `ano_assinatura < 2016` e limpa identificador pessoal), `stg_dim_datas`; `stg_codigo_pessoa_fisica` é tabela |
| `intermediate` | dbt (view) | agregações por órgão/fornecedor/modalidade/ramo, concentração de fornecedor, evolução anual; `int_contratos_ramo`, `int_contratos_repetidos`, `int_contratos_grupo`, `int_contratos_valor`, `int_conferencia_registro` e `int_orgaos` são tabelas — base para as marts, não consumido direto pela API |
| `marts` | dbt (table) | dimensões (`dim_*`), fatos (`fct_*`), as 4 marts analíticas, `mart_pipeline_metadata` e as tabelas do site; é o único schema que a API consulta |
| `control` | CLI `ingest` | `pipeline_metadata` — registro da última carga, fora do dbt; `carga_sigef` e `carga_sicop` guardam a data de cada sistema e só mudam quando o arquivo traz registros dele. O `dbt run` cria as duas se faltarem |

## Ingestão — manual, sem cron automático

Não há `CronJob` k3s nem crontab de host disparando a ingestão hoje. O
cron diário que existia (linha de cron do pipeline, `run` do serviço no
compose do repo `infra`) foi
**removido deliberadamente** na spec 030 (data divergente entre repositorios; ver nota na spec 030): a fonte CKAN automatizável que o
cron dependia está congelada desde set/2025, e um disparo automático
baseado em `ETag`/`Last-Modified` do link antigo arriscava sobrescrever
silenciosamente o histórico 2011–2020 que só existe porque foi trazido
manualmente. Hoje o fluxo é o da spec [[039-estrategia-atualizacao-dados-portal]]:

1. Export manual do CSV na consulta de contratos do Portal da Transparência.
2. `ingest upsert <arquivo.csv> --dry-run` mostra quantas linhas seriam
   inseridas, atualizadas e preservadas, sem gravar.
3. `ingest upsert <arquivo.csv>` pede confirmação (ou aplica direto com
   `--yes`) e grava em `raw.contratos`.
4. `dbt run && dbt test` recalcula staging → marts. **Nunca `dbt seed` nem
   `dbt build` em base real:** os dois recarregam `raw.contratos` com os dados
   fictícios de teste. A macro `trava_seed_contratos` os bloqueia quando
   `PERMITE_SEED_CONTRATOS=1` não está definida; só o CI e o compose local a
   definem.

### CLI `ingest` (`ingest/`)

Binário estático em Go ([[046-cli-ingestao-go]]), com dois subcomandos:

| Subcomando | Papel |
|---|---|
| `upsert` | Exige o cabeçalho com as 51 colunas, repara aspas fora da RFC 4180, aceita quebra de linha dentro de campo, descarta duplicatas do próprio arquivo e aborta sem gravar se alguma linha for inválida. `COPY`, preview, `INSERT ... ON CONFLICT DO UPDATE` e registro em `control.pipeline_metadata` ocorrem numa única transação. Encoding padrão: `iso-8859-1` |
| `gen-seed` | Gera o CSV fictício e determinístico usado nos testes, no CI e no ambiente local. O arquivo (`dbt/seeds/contratos.csv`) não é versionado |

O destino fica atrás da interface `Sink` (`ingest/internal/sink`), hoje só
com PostgreSQL.

### Rotina antiga (removida)

A rotina que baixava o CSV do CKAN (`dbt/scripts/ingest.sh` e o subcomando
`ingest process`) saiu do repositório: dependia de um CSV versionado e a fonte
deixou de existir. Histórico em [[009-automacao-da-ingestao]] e
[[030-ingestao-manual-upsert]]. A imagem do pipeline
(`dbt/Dockerfile.pipeline`) continua em uso, com dbt e o binário `ingest`, sem
dado de contrato.

## Deploy

Imagem Docker (`compras-publicas-api`, API + frontend juntos desde a spec
[[022-deploy-fastapi-frontend-k3s]]), construída por `api/Dockerfile` em três
estágios:

1. `node:22-slim` gera o build do frontend (`web/`);
2. `golang:1.26-alpine` embute templates e estáticos (`embed.FS`) e compila o
   binário estático (`CGO_ENABLED=0`);
3. `gcr.io/distroless/static-debian12` recebe só o binário, sem shell nem
   gerenciador de pacotes, com UID 1000.

A imagem é publicada no GHCR por `.github/workflows/build-and-push.yml`,
disparado em push para `main` que toque `dbt/`, `ingest/`, `api/`, `web/` ou o
próprio workflow. Antes de publicar, o CI roda `dbt build`, `sqlfluff`, os
testes do frontend e `go test -race` (unitários e de integração, contra um
PostgreSQL real, [[033-suite-testes-automatizada]]), além de um smoke test da
imagem.

- **Staging**: Argo CD com `automated`/`selfHeal` — o próprio CI atualiza
  `deploy/k8s/overlays/staging/kustomization.yaml` (`newTag`) a cada push
  em `main` e o Argo CD sincroniza sozinho. Não editar esse `newTag` manualmente
  em condição normal.
- **Produção**: promoção manual — editar
  `deploy/k8s/overlays/production/kustomization.yaml` (`newTag` = um SHA já
  validado em staging) e disparar o sync do Argo CD. GitHub Actions nunca
  decide o que roda em produção.
- 2 réplicas em produção (gap de connection pool do Postgres compartilhado
  durante restart de liveness, decisão registrada no `kustomization.yaml`
  de produção); staging roda com o default do `base` (1 réplica). App é
  stateless — API de leitura, sem sessão local, então múltiplas réplicas
  não exigem coordenação.
- Na troca de versão, o pod que sai atende por mais 5 s (`preStop`) e termina os pedidos em andamento, por
  até 95 s. O `terminationGracePeriodSeconds` cobre os dois ([spec 071](../specs/071-troca-de-versao-sem-perder-pedidos/spec.md)).
- O container roda com `runAsNonRoot`, `readOnlyRootFilesystem`, sem
  escalonamento de privilégio e sem capabilities.
- `/health` executa `SELECT 1` no pool real (`pgxpool`, `api/internal/db`),
  com timeout de 3 s, e responde `503` se falhar — não é rota estática.
  `readinessProbe` e `livenessProbe` apontam para lá.
- No startup, o binário encerra com erro se o banco não responder ou se o
  manifest do Vite estiver ausente. Em `SIGTERM`, drena as requisições em
  andamento antes de sair.
- Fronteira de quem é dono de qual manifest: `Deployment`, `Service`,
  `Ingress` interno e `NetworkPolicy` de egress da API vivem neste repo
  (`deploy/k8s/`); o recurso `Application` do Argo CD e a borda pública vivem
  no mono-repo `infra`. A spec [[010-fronteira-deploy-argocd]] registra a
  divisão original, em que `Ingress` e `NetworkPolicy` também ficavam no
  `infra`.

## Identificador pessoal

A limpeza é feita em `stg_contratos`, num ponto só, pelas macros de
`dbt/macros/identificador_pessoal.sql`:

- **Pessoa física** sai com `nm_contratado = 'Pessoa física'` e com um código
  sequencial em `id_contratado` (`stg_codigo_pessoa_fisica`), sorteado a cada
  execução do dbt e sem relação com o documento. Não usar esse código como
  endereço permanente.
- **Demais nomes** perdem o número pessoal que a fonte acrescenta.
- **Objeto, resumo e local de execução** trocam o identificador por
  `[removido]`. Número de contrato, processo, telefone e CNPJ ficam.
- **Contrato que trata de uma pessoa determinada** (paciente, pessoa acolhida, funeral)
  recebe `fl_texto_omitido`: resumo e objeto viram um texto fixo e o local fica vazio.
  O ramo usa `ds_resumo_original` e `ds_objeto_original`, que não saem do staging.
- **Número de processo judicial** e **nome do contratado pessoa física** viram
  `[removido]` no texto dos demais contratos.
- **Nomes de fiscais e representantes** não passam de `raw.contratos`.

`assert_marts_sem_identificador_pessoal`, `assert_marts_sem_nome_de_representante`,
`assert_marts_sem_pessoa_determinada` e `assert_marts_sem_nome_de_pessoa_fisica` conferem as marts a cada `dbt test`.
CNPJ é exibido por completo ([[012-eixo-frontend-biblioteca-grafico]]).

## Detalhes técnicos importantes

### Um único binário serve a API e as páginas
O roteador é `chi` (`api/internal/httpapi/server.go`) e atende:

- **`/api/v1/*`** (`api/internal/httpapi/handlers`), registradas no Huma v2,
  que valida os parâmetros (`422` quando inválidos) e gera o OpenAPI 3.1 em
  `/openapi.json` e `/docs`. O site usa `home/resumo`, `orgaos/lista`,
  `orgaos/{slug}/resumo`, `fornecedores/lista`, `fornecedores/{raiz}/resumo`,
  `contratos`, `contratos/filtros`, `contratos/{ug}/{slug}`, `busca`,
  `metodologia/resumo` e três CSVs (`api/internal/site`). Os 15 domínios antigos
  respondem marcados como `deprecated`: `anos-disponiveis`,
  `kpis-resumo`, `modalidades`, `ramos`, `orgaos`, `perfil-fornecedores`,
  `qualidade-dado-orgao`, `top-aditivos`, `variacao-prazo-modalidade`,
  `variacao-custo-modalidade`, `concentracao-fornecedor`,
  `contratos-temporal`, `diversidade-vencedores` (+ `/resumo`),
  `escalada-custo` (+ `/resumo`) e `fornecedor-por-segmento`
  (+ `/contratos`).
- **As páginas** em `html/template` (`api/internal/webpages/rotas.go`,
  `api/webembed/templates`), que montam cabeçalho, título e descrição; os dados
  chegam pelo navegador, via `/api/v1/*`. As páginas de empresa, órgão, ramo e ano
  saem prontas do servidor ([spec 070](../specs/070-fornecedor-pronto-no-servidor/spec.md) e
  [spec 072](../specs/072-orgao-ramo-e-ano-prontos-no-servidor/spec.md)). Órgão, empresa ou contrato que não
  existe responde `404` com página própria.
- **15 redirects `308`** das URLs antigas ([ADR-003](../adr/003-site-por-pergunta-e-sistema-visual-proprio.md)), direto ao destino
  final, mais `/sitemap.xml`, `/robots.txt`, `/static/*` e `/health`.

### Acesso a dados
- O site usa SQL escrito à mão em `api/internal/site`, com filtros sempre por
  parâmetro. As queries dos endpoints antigos ficam em
  `api/sql/queries/marts.sql`, e o `sqlc` gera o código tipado em
  `api/internal/sqlc`. Ao expor uma coluna nova de mart, atualizar a
  query e o schema em `api/sql/schema/` e gerar de novo.
- `/api/v1/escalada-custo` é a exceção: usa `pgx` direto e escreve o JSON linha
  a linha, sem montar o resultado inteiro em memória. Aceita `limit` (até
  5.000) e `offset`.
- Pool explícito de conexões em `api/internal/db/pool.go`
  ([[043-pool-conexoes-explicito]]).
- Ordenar dinheiro sempre pela coluna numérica da tabela, com apelido de tabela
  (`m.vl_variacao`): o apelido convertido com `::text` ordena como texto.
- Cache em memória por réplica, com TTL configurável (`CACHE_TTL_SECONDS`,
  padrão 300 s), na página inicial, na metodologia, nas listas sem filtro e em
  `anos-disponiveis`, `kpis-resumo`, `modalidades`, `ramos` e `orgaos`. No site,
  pedidos simultâneos esperam uma consulta só.
- Os CSVs saem linha a linha, no máximo três ao mesmo tempo por réplica e 50 mil
  linhas em contratos.

### Pessoa física, busca e endereço público
- Pessoa física não entra em busca, ranking, página de fornecedor nem sitemap; no
  contrato aparece só como "Pessoa física".
- Busca com 11 dígitos não consulta o banco, e o texto buscado não vai para o log
  da aplicação.
- `PUBLIC_BASE_URL` define o endereço usado em link canônico, sitemap e imagem de
  compartilhamento; o padrão é o de produção.

### Filtros de ano sempre passam pelo piso de `anos-disponiveis`
Qualquer página/rota que aceite filtro de ano (`ano_inicio`/`ano_fim`,
`dt_inicio_de`) deve respeitar o piso de 2016 vindo de
`/api/v1/anos-disponiveis` — nunca aceitar ano abaixo disso vindo de input
do usuário sem validar contra esse piso, senão a UI pode pedir dado que o
staging já cortou e receber resultado vazio silenciosamente.

### `web/` é Vite + TypeScript, build versionado por hash de conteúdo
Cada página baixa só o próprio código. Não há biblioteca de gráficos: as barras e
o mapa são HTML e CSS, com cálculo em `web/src/mapa.ts` e cores em
`web/src/style.css`.

O build sai em `api/webembed/static` e é embutido no binário; a API lê o
`manifest.json` do Vite para achar o bundle. Os tipos TypeScript vêm de
`/openapi.json` (`npm run generate-types`).

Cache-busting via nome de arquivo com hash ([[027-cache-busting-vite-static]])
— ao validar um deploy em staging/produção, confirmar o hash do bundle
servido (`main-<hash>.js`/`.css`) contra o hash esperado do commit, não só
assumir que o container novo está servindo o build novo (bind-mount local
pode servir build obsoleto, já aconteceu — ver memória de sessão sobre
docker-compose local).

## Ver também
- `CLAUDE.md` (raiz) — regras não-negociáveis, fronteira de infra, status
  de migração e histórico de incidentes/deploys reais.
- `docs/memory/constitution.md` — regra de fronteira entre este documento
  e o repositório `infra` (nunca dado operacional físico aqui).
- [[010-fronteira-deploy-argocd]] — decisão formal da fronteira de deploy.
- [ADR-002](../adr/002-migracao-serving-api-fastapi-para-go.md), [[046-cli-ingestao-go]] e
  [[047-serving-api-go]] — migração da ingestão e da API para Go.
- [[030-ingestao-manual-upsert]] e [[039-estrategia-atualizacao-dados-portal]] —
  decisão vigente de ingestão.
- [[034-fronteira-cobertura-temporal-2016]] — decisão do piso de 2016.

## Conferência em produção (qualquer agente ou script)

Pedido automático aos sites em produção (`curl`, Python, script solto) segue três regras:

- **User-agent `AceiteProducao/1.0`**, sempre. `python-requests`, `curl/7` e user-agent vazio são recusados pelo nginx com 444.
- **Um pedido por vez, com pelo menos 2 s entre eles.**
- **Recebeu 403, 429 ou 444: parar e avisar o responsável.** Não insistir nem trocar para user-agent de navegador.

```python
import time, requests
s = requests.Session()
s.headers["User-Agent"] = "AceiteProducao/1.0"
for url in urls:
    r = s.get(url, timeout=15)
    if r.status_code in (403, 429, 444):
        break
    time.sleep(2)
```

Com `curl`: `curl -s -A 'AceiteProducao/1.0' --max-time 15 https://contratos-sc.jeysel.dev/` e `sleep 2` entre pedidos.

