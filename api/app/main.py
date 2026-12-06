import asyncio
import json
from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse, RedirectResponse
from fastapi.staticfiles import StaticFiles
from fastapi.templating import Jinja2Templates

from app.db import close_pool, get_connection, open_pool
from app.routers import (
    anos_disponiveis,
    concentracao_fornecedor,
    contratos_temporal,
    diversidade_vencedores,
    escalada_custo,
    fornecedor_por_segmento,
    kpis_resumo,
    modalidades,
    orgaos,
    perfil_fornecedores,
    qualidade_dado_orgao,
    ramos,
    top_aditivos,
    variacao_custo_modalidade,
    variacao_prazo_modalidade,
)

APP_DIR = Path(__file__).resolve().parent
STATIC_DIR = APP_DIR / "static"


def _load_main_entry() -> dict:
    """Lê o manifest do Vite (spec 027) e resolve o nome real, com hash de
    conteúdo, do entrypoint `src/main.ts` — falha explícita se o build do
    frontend não rodou, em vez de cair pra um nome fixo (reintroduziria o bug
    de cache que esta spec corrige)."""
    manifest_path = STATIC_DIR / ".vite" / "manifest.json"
    if not manifest_path.exists():
        raise RuntimeError(
            f"manifest do Vite não encontrado em {manifest_path} — rode "
            "`npm run build` em web/ antes de iniciar a API (spec 027)"
        )
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    entry = manifest.get("src/main.ts")
    if entry is None or "file" not in entry:
        raise RuntimeError(
            f"manifest do Vite ({manifest_path}) não tem entrada válida para "
            "src/main.ts (spec 027)"
        )
    return entry


_main_entry = _load_main_entry()
STATIC_MAIN_JS = f"/static/{_main_entry['file']}"
STATIC_MAIN_CSS = [f"/static/{css}" for css in _main_entry.get("css", [])]


@asynccontextmanager
async def lifespan(app: FastAPI):
    await open_pool()
    yield
    await close_pool()


app = FastAPI(
    title="Compras Públicas SC — API",
    description="Serving layer para as marts do pipeline dbt (spec 007/012).",
    version="0.1.1",
    lifespan=lifespan,
)

for router in (
    anos_disponiveis.router,
    escalada_custo.router,
    diversidade_vencedores.router,
    contratos_temporal.router,
    concentracao_fornecedor.router,
    fornecedor_por_segmento.router,
    orgaos.router,
    modalidades.router,
    ramos.router,
    qualidade_dado_orgao.router,
    variacao_custo_modalidade.router,
    variacao_prazo_modalidade.router,
    kpis_resumo.router,
    perfil_fornecedores.router,
    top_aditivos.router,
):
    app.include_router(router, prefix="/api/v1")


HEALTH_CHECK_TIMEOUT_SECONDS = 3.0


@app.get("/health", include_in_schema=False)
async def health() -> JSONResponse:
    """Testa o banco via SELECT 1.

    Usa o pool de produção real (não uma conexão avulsa), pra que um pool
    travado (ex: incidente 27/08, ver pendencias.md do repo infra) apareça
    como falha do probe em vez de passar despercebido.
    """
    try:
        async with asyncio.timeout(HEALTH_CHECK_TIMEOUT_SECONDS):
            async with get_connection() as conn:
                await conn.execute("SELECT 1")
    except Exception:
        return JSONResponse(status_code=503, content={"status": "unhealthy"})
    return JSONResponse(status_code=200, content={"status": "ok"})


app.mount("/static", StaticFiles(directory=STATIC_DIR), name="static")
templates = Jinja2Templates(directory=APP_DIR / "templates")
templates.env.globals["main_js"] = STATIC_MAIN_JS
templates.env.globals["main_css"] = STATIC_MAIN_CSS


@app.middleware("http")
async def cache_control_hashed_assets(request: Request, call_next):
    """Cache-Control de longa duração só nos arquivos com hash de conteúdo no
    nome (`/static/assets/...`, gerados pelo Vite) — seguro porque qualquer
    mudança de conteúdo muda o nome do arquivo (spec 027). Assets sem hash
    (ex.: favicon.svg/icons.svg, copiados de web/public/) NÃO recebem esse
    cache: mantêm a validação padrão do StaticFiles (ETag/Last-Modified)."""
    response = await call_next(request)
    if request.url.path.startswith("/static/assets/"):
        response.headers["Cache-Control"] = "public, max-age=31536000, immutable"
    return response

# (rota, template, data-page) — 7 páginas consolidadas por domínio analítico
# (ADR-001). As URLs antigas (/graficos/*, /relatorios/*, /metodologia) são
# mantidas via RedirectResponse 308 para preservar links existentes.
_PAGES = (
    ("/", "home.html", "home"),
    ("/serie-temporal", "grafico_serie_temporal.html", "serie-temporal"),
    ("/aditivos", "pagina_aditivos.html", "aditivos"),
    ("/fornecedores", "pagina_fornecedores.html", "fornecedores"),
    ("/segmentos", "pagina_segmentos.html", "segmentos"),
    ("/orgaos", "pagina_orgaos.html", "orgaos"),
    ("/qualidade", "pagina_qualidade.html", "qualidade"),
)

_REDIRECTS = (
    ("/graficos/serie-temporal", "/serie-temporal"),
    ("/graficos/escalada-custo", "/aditivos"),
    ("/relatorios/variacao-custo-modalidade", "/aditivos#modalidade"),
    ("/relatorios/variacao-prazo-modalidade", "/aditivos"),
    ("/graficos/concentracao-fornecedor", "/fornecedores"),
    ("/relatorios/perfil-fornecedores", "/fornecedores#perfil"),
    ("/graficos/fornecedor-por-segmento", "/segmentos"),
    ("/relatorios/fornecedor-por-segmento", "/segmentos#contratos"),
    ("/graficos/diversidade-vencedores", "/orgaos"),
    ("/relatorios/perfil-orgaos", "/orgaos#perfil"),
    ("/relatorios/qualidade-dado-orgao", "/qualidade"),
    ("/metodologia", "/qualidade#metodologia"),
)

for path, template_name, page in _PAGES:

    def _make_page_view(template_name: str = template_name, page: str = page):
        async def _view(request: Request):
            return templates.TemplateResponse(request, template_name, {"page": page})

        return _view

    app.add_api_route(path, _make_page_view(), methods=["GET"], include_in_schema=False)

for old_path, target_path in _REDIRECTS:

    def _make_redirect(target: str = target_path):
        async def _redirect():
            return RedirectResponse(url=target, status_code=308)

        return _redirect

    app.add_api_route(old_path, _make_redirect(), methods=["GET"], include_in_schema=False)
