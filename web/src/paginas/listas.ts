// Órgãos e Fornecedores: mesma mecânica de busca, ano, tabela e CSV.
import { pedir, umPorVez } from "../api.ts";
import { achar, h, link } from "../dom.ts";
import { contar, data, numero, raizCNPJ, reais, reaisPorExtenso } from "../formato.ts";
import { aberturaFornecedores, aberturaOrgaos, periodoPorExtenso } from "../frases.ts";
import { carregando, falha, limpar, vazio } from "../partes/estados.ts";
import { paginar } from "../partes/paginas.ts";
import { lista } from "../partes/tabela.ts";
import type { Corte, ListaFornecedores, ListaOrgaos } from "../tipos.ts";
import { gravarURL, lerBusca, montarBusca, type Estado } from "../url.ts";

const TODOS = "todos";

/** O ano pedido, no formato da API: sem ano, vale o do corte. */
const paramAno = (ano: string): Estado => (ano === TODOS ? { todos_os_anos: "true" } : { ano });

const quando = (ano: number, corte: Corte): string =>
  ano === 0 ? `De 2016 a ${data(corte.data)}` : ano === corte.ano ? maiuscula(periodoPorExtenso(corte)) : `Ano de ${ano}`;

const maiuscula = (s: string): string => s.charAt(0).toUpperCase() + s.slice(1);

function preencherAnos(sel: HTMLSelectElement, anos: number[], corte: Corte, atual: string): void {
  sel.replaceChildren(
    ...anos.map((a) => h("option", { value: a === corte.ano ? "" : a }, a === corte.ano ? `${a} (até ${data(corte.data).slice(0, 5)})` : String(a))),
    h("option", { value: TODOS }, "Todos os anos"));
  sel.value = atual;
}

interface Pagina<T> {
  chaves: readonly string[];
  caminho: (e: Estado) => string;
  csv: (e: Estado) => string;
  desenhar: (dados: T, e: Estado, ir: (muda: Estado) => void) => void;
}

function ligar<T extends { anos: number[]; corte: Corte }>(p: Pagina<T>): void {
  const form = achar<HTMLFormElement>("filtros");
  const q = achar<HTMLInputElement>("q");
  const ano = achar<HTMLSelectElement>("ano");
  const aviso = achar("estado");
  const tabela = achar("lista");
  const sinal = umPorVez();
  let estado = lerBusca(window.location.search, p.chaves);

  const abrir = async (): Promise<void> => {
    if (tabela.childElementCount === 0) carregando(aviso, 8);
    tabela.classList.add("carregando");
    achar<HTMLAnchorElement>("csv").href = p.csv(estado);
    try {
      const dados = await pedir<T>(p.caminho(estado), sinal());
      limpar(aviso);
      preencherAnos(ano, dados.anos, dados.corte, estado.ano ?? "");
      p.desenhar(dados, estado, ir);
      tabela.classList.remove("carregando");
    } catch (e) {
      if (e instanceof DOMException) return;
      tabela.replaceChildren();
      tabela.classList.remove("carregando");
      falha(aviso, e, () => void abrir());
    }
  };
  const ir = (muda: Estado, modo: "push" | "replace" = "push"): void => {
    estado = { ...estado, ...muda };
    gravarURL(montarBusca(estado), modo);
    void abrir();
  };

  q.value = estado.q ?? "";
  let relogio: number | undefined;
  q.addEventListener("input", () => {
    window.clearTimeout(relogio);
    relogio = window.setTimeout(() => ir({ q: q.value.trim(), pagina: "" }, "replace"), 250);
  });
  ano.addEventListener("change", () => ir({ ano: ano.value, pagina: "" }));
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    window.clearTimeout(relogio);
    ir({ q: q.value.trim(), pagina: "" });
  });
  window.addEventListener("popstate", () => {
    estado = lerBusca(window.location.search, p.chaves);
    q.value = estado.q ?? "";
    void abrir();
  });
  void abrir();
}

export function orgaos(): void {
  const inativos = achar<HTMLButtonElement>("inativos");
  let alternar = (): void => {};
  inativos.addEventListener("click", () => alternar());
  ligar<ListaOrgaos>({
    chaves: ["q", "ano", "inativos", "pagina"],
    caminho: (e) => `/api/v1/orgaos/lista${montarBusca({ q: e.q ?? "", ...paramAno(e.ano ?? ""), sem_recentes: e.inativos === "sim" ? "true" : "", pagina: e.pagina ?? "" })}`,
    csv: (e) => `/api/v1/orgaos.csv${montarBusca(paramAno(e.ano ?? ""))}`,
    desenhar: (d, e, ir) => {
      const primeiro = d.itens[0];
      if (!e.q && (d.pagina ?? 1) === 1) achar("manchete").textContent = aberturaOrgaos(primeiro?.nome ?? "", primeiro?.frase ?? "", primeiro?.valor ?? 0, d.ano);
      achar("periodo").textContent = quando(d.ano, d.corte);
      achar("contagem").textContent = `${contar(d.registros, "órgão", "órgãos")}. No período, o Estado contratou ${reaisPorExtenso(d.total)} em ${numero(d.contratos)} contratos.`;
      const mostrando = e.inativos === "sim";
      inativos.hidden = !mostrando && d.sem_contratos_recentes === 0;
      inativos.setAttribute("aria-pressed", String(mostrando));
      inativos.textContent = mostrando ? "Esconder órgãos sem contratos recentes" : `Mostrar órgãos sem contratos recentes (${d.sem_contratos_recentes})`;
      alternar = () => ir({ inativos: mostrando ? "" : "sim", pagina: "" });
      const onde = achar("lista");
      if (d.itens.length === 0) return vazio(onde, "Nenhum órgão com esse nome. Tente parte do nome ou a sigla.");
      onde.replaceChildren(lista("Órgãos, do maior para o menor valor na assinatura", [
        {
          titulo: "Órgão", papel: "principal",
          celula: (o) => [link(`/orgaos/${o.slug}`, o.nome),
            h("span", { class: "sub so-estreito" }, contar(o.contratos, "contrato", "contratos") + (o.mediana === null ? "" : `, típico de ${reais(o.mediana)}`)),
            !o.ativo && h("span", { class: "sub" }, `Último contrato em ${data(o.ultimo_contrato)}`)],
        },
        { titulo: "Contratos", papel: "valor-apoio", celula: (o) => numero(o.contratos) },
        { titulo: "Contrato típico (mediana)", papel: "valor-apoio", celula: (o) => (o.mediana === null ? "" : reais(o.mediana)) },
        { titulo: "Maior contrato", papel: "valor-apoio", celula: (o) => (o.maior_valor === null ? "" : link(o.maior_href, reais(o.maior_valor))) },
        { titulo: "Total", papel: "valor", celula: (o) => h("strong", {}, reais(o.valor)) },
      ], d.itens));
      if (d.registros > d.por_pagina) {
        const nav = h("nav", { class: "paginas", "aria-label": "Páginas" });
        paginar(nav, d.pagina, d.por_pagina, d.registros, (n) => ir({ pagina: n === 1 ? "" : String(n) }));
        onde.append(nav);
      }
    },
  });
}

export function fornecedores(): void {
  ligar<ListaFornecedores>({
    chaves: ["q", "ano", "pagina"],
    caminho: (e) => `/api/v1/fornecedores/lista${montarBusca({ q: e.q ?? "", ...paramAno(e.ano ?? ""), pagina: e.pagina ?? "" })}`,
    csv: (e) => `/api/v1/fornecedores.csv${montarBusca({ q: e.q ?? "", ...paramAno(e.ano ?? "") })}`,
    desenhar: (d, e, ir) => {
      achar("manchete").textContent = aberturaFornecedores(d.dez_maiores, d.total, d.ano);
      achar("periodo").textContent = quando(d.ano, d.corte);
      achar("contagem").textContent = e.q
        ? `${contar(d.registros, "empresa encontrada", "empresas encontradas")} entre ${numero(d.empresas)}.`
        : `${contar(d.empresas, "empresa", "empresas")}. O total do período, com pessoas físicas, é ${reaisPorExtenso(d.total)}.`;
      const onde = achar("lista");
      paginar(achar("paginas"), d.pagina, d.por_pagina, d.registros, (n) => {
        ir({ pagina: n === 1 ? "" : String(n) });
        achar("filtros").scrollIntoView();
      });
      if (d.itens.length === 0) return vazio(onde, "Nenhuma empresa com esse nome ou CNPJ neste período. Tente parte do nome ou escolha todos os anos.");
      onde.replaceChildren(lista("Empresas, do maior para o menor valor na assinatura", [
        {
          titulo: "Empresa", papel: "principal",
          celula: (f) => [`${numero(f.posicao)}. `, f.raiz_cnpj ? link(`/fornecedores/${f.raiz_cnpj}`, f.nome) : f.nome,
            f.empresa_publica_estadual && h("span", { class: "marca-estado" }, "empresa pública estadual"),
            h("span", { class: "sub so-estreito" }, `${contar(f.contratos, "contrato", "contratos")}, ${contar(f.orgaos, "órgão", "órgãos")}`)],
        },
        { titulo: "CNPJ (raiz)", celula: (f) => (f.raiz_cnpj ? raizCNPJ(f.raiz_cnpj) : "") },
        { titulo: "Contratos", papel: "valor-apoio", celula: (f) => numero(f.contratos) },
        { titulo: "Órgãos", papel: "valor-apoio", celula: (f) => numero(f.orgaos) },
        { titulo: "Total", papel: "valor", celula: (f) => h("strong", {}, reais(f.valor)) },
      ], d.itens));
    },
  });
}
