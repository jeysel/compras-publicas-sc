# Tasks — Spec 052 (site por pergunta)

Status: [ ] draft  [ ] aprovado  [ ] em execução  [x] concluído em 27/12/2026

O dono do repositório autorizou commit, push e abertura do PR nesta spec. Merge e
promoção esperam aprovação.

### T1 — API nova e correções nos endpoints antigos
Nível: médio (os endpoints antigos continuam no ar).
Caminhos: `api/`.
Aceite:
- [x] `go test -race -tags=integration ./...` → `ok` em todos os pacotes.
- [x] Total de 2026 e do mesmo período de 2025 igual ao de uma consulta escrita à
  parte, em cópia da base real.

### T2 — Páginas, redirecionamentos, sitemap e 404
Nível: médio (troca os endereços públicos).
Caminhos: `api/internal/webpages/`, `api/webembed/templates/`.
Aceite:
- [x] `go test -tags=integration -run 'Paginas|Redirecionamentos|Sitemap' ./internal/httpapi` → `ok`.

### T3 — Frontend
Nível: médio.
Caminhos: `web/`.
Aceite:
- [x] `npm test` e `npm run build` → sem falha.
- [x] 156 capturas (26 telas, 390, 768 e 1280 px, dois temas), conferidas por script:
  sem erro de console inesperado e sem estouro horizontal. Cada tela foi vista em pelo
  menos uma largura e um tema.

### T4 — Documentação e limpeza
Nível: baixo.
Caminhos: `README.md`, `docs/`, `dbt/models/**/schema/`.
Aceite:
- [x] ADR-003, steering e README descrevem o site novo; spec 051 implementada.

### T5 — Staging
Nível: médio. Depende da aprovação do merge.
Caminhos: nenhum.
Aceite:
- [x] Memória, tempo e tamanho por endpoint dentro de R25: 6 MiB parado; página inicial
  em até 23 ms e 38 KB sem compressão; busca em até 256 ms. Em 2 min com 5 usuários e
  CSV completo: pico de 39 MiB, 0 erros, e 95% dos pedidos no limite. Os piores passaram:
  página inicial 304 ms, busca 685 ms.
- [x] 15 redirecionamentos com status e destino certos.
- [x] Nenhum identificador pessoal nas respostas e no HTML.
- [x] Destaques e total do ano iguais aos do banco.

### T6 — Produção
Nível: alto. Depende de aprovação própria.
Caminhos: `deploy/k8s/overlays/production/kustomization.yaml`.
Aceite:
- [x] Site conferido página por página depois da troca da tag: imagem `ef74fe2`, 2
  réplicas sem reinício, 15 redirecionamentos e números iguais aos do banco.
