import { pedir, umPorVez } from "../api.ts";
import { achar, h, link, trocar, type Filho } from "../dom.ts";
import { comSinal, contar, data, numero, raizCNPJ, reaisPorExtenso, reais } from "../formato.ts";
import { FAIXAS, foraDaSoma, MOTIVOS, nomeFornecedor, tabelaContratos, TIPOS, type Visao } from "../partes/contratos.ts";
import { carregando, falha, limpar, vazio } from "../partes/estados.ts";
import { paginar } from "../partes/paginas.ts";
import type { Contrato, Filtros, ListaContratos } from "../tipos.ts";
import { gravarURL, lerBusca, montarBusca, type Estado } from "../url.ts";

const CHAVES = ["aba", "motivo", "prazo", "q", "ramo", "orgao", "ano", "forma", "tipo", "faixa", "fornecedor", "ordenar", "pagina"] as const;
const PADRAO: Estado = { aba: "todos" };
const ABAS_API = ["todos", "aumentos", "reducoes", "terminam-em-breve", "fora-da-soma"] as const;
const ABAS_VISIVEIS = ["todos", "mudancas", "terminam-em-breve", "fora-da-soma"] as const;

export type AbaAPI = (typeof ABAS_API)[number];
export type AbaVisivel = (typeof ABAS_VISIVEIS)[number];

/** Mantém os endereços antigos (aba=aumentos e aba=reducoes) sob a aba "Mudanças de valor". */
export function normalizarAba(valor: string | undefined): { aba: AbaAPI; abaVisivel: AbaVisivel } {
  if (valor === "mudancas") return { aba: "aumentos", abaVisivel: "mudancas" };
  if (valor === "aumentos" || valor === "reducoes") return { aba: valor, abaVisivel: "mudancas" };
  if (valor === "terminam-em-breve") return { aba: "terminam-em-breve", abaVisivel: "terminam-em-breve" };
  if (valor === "fora-da-soma") return { aba: "fora-da-soma", abaVisivel: "fora-da-soma" };
  return { aba: "todos", abaVisivel: "todos" };
}

/** A faixa compara o valor que entra na soma: sai em outra aba, nas atas e quando a chave não existe. */
export const ajustarFaixa = (estado: Estado): Estado =>
  normalizarAba(estado.aba).aba === "todos" && estado.tipo !== "ata" && FAIXAS[estado.faixa ?? ""] !== undefined ? estado : { ...estado, faixa: "" };

export interface FiltroAtivo {
  chave: string;
  texto: string;
}

/** O que já se sabe dos nomes: as opções dos campos e as empresas que a API devolveu. */
export interface Nomes {
  filtros?: Pick<Filtros, "ramos" | "orgaos" | "formas"> | undefined;
  empresas: ReadonlyMap<string, string>;
}

/** Um item por filtro que muda a lista. Nome que ainda não chegou espera, para a tela não mostrar um código. */
export function filtrosAtivos(estado: Estado, nomes: Nomes): FiltroAtivo[] {
  const opcao = (campo: "ramos" | "orgaos" | "formas") => (v: string): string | undefined =>
    nomes.filtros && (nomes.filtros[campo]?.find((o) => o.valor === v)?.nome ?? v);
  const igual = (v: string): string => v;
  const filtros: [string, string, (v: string) => string | undefined][] = [
    ["q", "Busca", igual],
    ["motivo", "Motivo", (v) => MOTIVOS[v] ?? v],
    ["ramo", "Ramo", opcao("ramos")],
    ["orgao", "Órgão", opcao("orgaos")],
    ["ano", "Ano", igual],
    ["forma", "Forma", opcao("formas")],
    ["tipo", "Tipo", (v) => TIPOS[v as Contrato["tipo"]] ?? v],
    ["faixa", "Faixa de valor", (v) => FAIXAS[v] ?? v],
    ["fornecedor", "Empresa", (v) => nomes.empresas.get(v)],
  ];
  return filtros.flatMap(([chave, rotulo, nome]) => {
    const valor = estado[chave] ?? "";
    const texto = valor === "" ? undefined : nome(valor);
    return texto === undefined ? [] : [{ chave, texto: `${rotulo}: ${texto}` }];
  });
}

const TEXTOS: Record<string, string> = {
  aumentos: "O aumento reúne prorrogações, reajustes e acréscimos, e não indica irregularidade. Muitos contratos foram renovados por vários anos: o valor na assinatura cobre só o primeiro período, e o valor atualizado soma todos.",
  reducoes: "Na maioria dos casos é saldo não usado no encerramento, não corte do contrato. A redução não indica irregularidade.",
  "terminam-em-breve": "A data de fim é a publicada pelo Estado. O contrato pode ser prorrogado, substituído ou encerrado. Esta lista não diz qual será o caso. Obras ficam fora desta lista porque os dados delas param antes.",
  "fora-da-soma": "Registros que a fonte publica, mas que não somamos. Estar aqui não indica irregularidade: em geral é cadastro incompleto, repetido ou com valor a confirmar.",
};

const ORDENS: Record<string, [string, string][]> = {
  todos: [["", "Mais recentes"], ["antigos", "Mais antigos"], ["maior", "Maior valor"], ["menor", "Menor valor"]],
  aumentos: [["", "Maior aumento"], ["recentes", "Mais recentes"], ["maior", "Maior valor na assinatura"]],
  reducoes: [["", "Maior redução"], ["recentes", "Mais recentes"], ["maior", "Maior valor na assinatura"]],
  "terminam-em-breve": [["", "Fim mais próximo"], ["maior", "Maior valor na assinatura"], ["menor", "Menor valor na assinatura"], ["recentes", "Mais recentes"]],
  "fora-da-soma": [["", "Maior valor"], ["menor", "Menor valor"], ["recentes", "Mais recentes"], ["antigos", "Mais antigos"]],
};

function resumoDoRamo(d: ListaContratos): void {
  const onde = achar("ramo-resumo");
  const r = d.ramo;
  onde.hidden = r === undefined || d.total.contratos === 0;
  if (r === undefined || onde.hidden) return;
  const m = r.maior_contrato;
  trocar(onde,
    h("div", { class: "larga" },
      h("h2", {}, `${r.nome}: ${reaisPorExtenso(d.total.valor)} em ${contar(d.total.contratos, "contrato", "contratos")}`),
      h("p", { class: "nota" }, "Pela classificação do Estado e, quando ela é ampla ou falta, pelo texto do contrato. ", link("/metodologia#ramo", "Como calculamos"))),
    m && h("div", {},
      h("h3", {}, "Maior contrato"),
      h("p", {}, link(m.href, reais(m.valor_na_soma ?? 0)), `, com ${m.fornecedor.replace(/\.$/, "")}. ${m.objeto}`),
      h("p", { class: "nota" }, `${m.orgao}, assinado em ${data(m.assinatura)}`)),
    r.fornecedores.length > 0 && h("div", {},
      h("h3", {}, "Principais fornecedores"),
      h("ol", {}, ...r.fornecedores.map((f) => h("li", {}, h("span", {}, nomeFornecedor(f.nome, f.raiz_cnpj)), h("span", {}, reais(f.valor)))))));
}

/** Todos os motivos, com quantos registros cada um tem com os outros filtros. */
function preencherMotivos(d: ListaContratos, atual: string): void {
  const total = (d.motivos ?? []).reduce((s, m) => s + m.registros, 0);
  const qt = (codigo: string): number => d.motivos?.find((m) => m.codigo === codigo)?.registros ?? 0;
  const sel = achar<HTMLSelectElement>("motivo");
  sel.replaceChildren(
    h("option", { value: "" }, `Todos (${numero(total)})`),
    ...Object.entries(MOTIVOS).map(([codigo, nome]) => h("option", { value: codigo }, `${nome} (${numero(qt(codigo))})`)));
  sel.value = atual;
}

function contagem(d: ListaContratos, visao: Visao, estado: Estado): Filho[] {
  const t = d.total;
  if (t.registros === 0) return [];
  if (visao === "aumentos" || visao === "reducoes") {
    return [`${contar(t.contratos, "contrato", "contratos")}, com diferença somada de ${comSinal(t.diferenca)}. Na assinatura, valiam ${reaisPorExtenso(t.valor)}.`];
  }
  if (visao === "terminam-em-breve") {
    const meses = estado.prazo === "6" || estado.prazo === "12" ? estado.prazo : "3";
    const ref = d.corte.sigef || d.corte.data;
    return [`Situação em ${data(ref)}: ${contar(t.contratos, "contrato", "contratos")} de bens e serviços com fim nos próximos ${meses} meses, somando ${reaisPorExtenso(t.valor)} na assinatura.`];
  }
  if (visao === "fora-da-soma") return [`${contar(t.registros, "registro", "registros")} fora da soma, com o motivo em cada um.`];
  const oque = visao === "atas"
    ? `${contar(t.contratos, "ata", "atas")}, com limite somado de ${reaisPorExtenso(t.valor)}.`
    : `${contar(t.contratos, "contrato", "contratos")}, somando ${reaisPorExtenso(t.valor)} na assinatura.`;
  const depois = t.registros - t.contratos - t.fora_da_soma;
  const { q, ramo, orgao, ano, tipo, fornecedor } = estado;
  return [oque,
    visao === "todos" && ano !== undefined && ano !== "" && h("span", { class: "nota" }, " ", link(`/anos/${ano}`, `Contratado e pago dos assinados em ${ano}`), "."),
    t.fora_da_soma > 0 && h("span", { class: "nota" }, ` A lista tem mais ${contar(t.fora_da_soma, "registro", "registros")} fora da soma, com o motivo em cada um. `,
      link(foraDaSoma({ q, ramo, orgao, ano, tipo, fornecedor }), "Por quê"), "."),
    depois > 0 && h("span", { class: "nota" }, ` ${depois === 1 ? "Outro 1 registro não entra" : `Outros ${numero(depois)} registros não entram`} na soma, com o motivo em cada um. `,
      link("/metodologia#fora-da-conta", "Entenda"), ".")];
}

export function iniciar(): void {
  const form = achar<HTMLFormElement>("filtros");
  const campos = ["motivo", "ramo", "orgao", "ano", "forma", "tipo", "faixa", "ordenar"].map((id) => achar<HTMLSelectElement>(id));
  const q = achar<HTMLInputElement>("q");
  const abas = ABAS_VISIVEIS.map((a) => achar<HTMLButtonElement>(`aba-${a}`));
  const escolhaMudanca = achar("escolha-mudanca");
  const subMudancas = (["aumentos", "reducoes"] as const).map((s) => achar<HTMLButtonElement>(`sub-${s}`));
  const escolhaPrazo = achar("escolha-prazo");
  const subPrazos = (["3", "6", "12"] as const).map((p) => achar<HTMLButtonElement>(`prazo-${p}`));
  const aviso = achar("estado");
  const tabela = achar("lista");
  const ativos = achar("ativos");
  const empresas = new Map<string, string>();
  let opcoes: Nomes["filtros"];
  let desenhados = "";
  let relogio: number | undefined;
  const sinal = umPorVez();
  let estado = ler();

  function ler(): Estado {
    const e = lerBusca(window.location.search, CHAVES, PADRAO);
    e.aba = normalizarAba(e.aba).aba;
    // Motivo que não existe mais, em endereço guardado, abre a aba inteira.
    if (e.aba !== "fora-da-soma" || MOTIVOS[e.motivo ?? ""] === undefined) e.motivo = "";
    if (e.aba !== "terminam-em-breve" || (e.prazo !== "6" && e.prazo !== "12")) e.prazo = "";
    return ajustarFaixa(e);
  }

  const aba = (): AbaAPI => normalizarAba(estado.aba).aba;

  /** Só redesenha quando muda, para o foco não se perder quando a lista chega. */
  const desenharAtivos = (): void => {
    const lista = filtrosAtivos(estado, { filtros: opcoes, empresas });
    const agora = JSON.stringify(lista);
    if (agora === desenhados) return;
    desenhados = agora;
    ativos.hidden = lista.length === 0;
    ativos.replaceChildren(...lista.map((f, i) =>
      h("button", { type: "button", class: "botao", "aria-label": `Remover filtro ${f.texto}`, click: () => remover(f.chave, i) },
        f.texto, h("span", { "aria-hidden": "true" }, "×"))));
  };

  const remover = (chave: string, posicao: number): void => {
    if (chave === "q") {
      window.clearTimeout(relogio);
      q.value = "";
    }
    ir({ [chave]: "" });
    ((ativos.children[posicao] as HTMLElement | undefined) ?? achar("contagem")).focus();
  };

  /** Põe o estado da URL nos campos; opção que não existe fica em branco. */
  const refletir = (): void => {
    const { aba: atual, abaVisivel } = normalizarAba(estado.aba);
    abas.forEach((b) => {
      const sim = b.dataset.aba === abaVisivel;
      b.setAttribute("aria-selected", String(sim));
      b.tabIndex = sim ? 0 : -1;
    });
    achar("painel").setAttribute("aria-labelledby", `aba-${abaVisivel}`);
    escolhaMudanca.hidden = abaVisivel !== "mudancas";
    subMudancas.forEach((b) => {
      b.setAttribute("aria-pressed", String(b.dataset.sub === atual));
    });
    const prazoAtual = estado.prazo === "6" || estado.prazo === "12" ? estado.prazo : "3";
    escolhaPrazo.hidden = atual !== "terminam-em-breve";
    subPrazos.forEach((b) => {
      b.setAttribute("aria-pressed", String(b.dataset.prazo === prazoAtual));
    });
    const texto = achar("texto-aba");
    achar("campo-motivo").hidden = atual !== "fora-da-soma";
    achar("campo-tipo").hidden = atual === "terminam-em-breve";
    achar("campo-faixa").hidden = atual !== "todos" || estado.tipo === "ata";
    texto.hidden = TEXTOS[atual] === undefined;
    texto.textContent = TEXTOS[atual] ?? "";
    achar("ordenar").replaceChildren(...(ORDENS[atual] ?? []).map(([v, t]) => h("option", { value: v }, t)));
    const ata = achar<HTMLSelectElement>("tipo").querySelector<HTMLOptionElement>('option[value="ata"]');
    if (ata) ata.hidden = ata.disabled = atual !== "todos";
    for (const c of campos) c.value = estado[c.id] ?? "";
    if (document.activeElement !== q) q.value = estado.q ?? "";
    desenharAtivos();
    const quantos = ["motivo", "q", "ramo", "orgao", "ano", "forma", "tipo", "faixa", "fornecedor"].filter((k) => (estado[k] ?? "") !== "").length;
    achar("abrir-filtros").textContent = quantos === 0 ? "Filtros" : `Filtros (${quantos})`;
    achar<HTMLButtonElement>("limpar").disabled = quantos === 0 && (estado.ordenar ?? "") === "";
  };

  const abrir = async (): Promise<void> => {
    refletir();
    if (tabela.childElementCount === 0) carregando(aviso, 8);
    tabela.classList.add("carregando");
    const busca = montarBusca(estado, PADRAO);
    const empresa = estado.fornecedor ?? "";
    const nomear = (nome: string | undefined): void => {
      if (empresa !== "" && (nome || !empresas.has(empresa))) empresas.set(empresa, nome ? nome : raizCNPJ(empresa));
      desenharAtivos();
    };
    achar<HTMLAnchorElement>("csv").href = `/api/v1/contratos.csv${montarBusca({ ...estado, pagina: "" }, PADRAO)}`;
    try {
      const d = await pedir<ListaContratos>(`/api/v1/contratos${busca}`, sinal());
      limpar(aviso);
      nomear(d.empresa);
      tabela.classList.remove("carregando");
      const visao: Visao = aba() === "todos" ? (estado.tipo === "ata" ? "atas" : "todos") : (aba() as Visao);
      trocar(achar("contagem"), ...contagem(d, visao, estado));
      if (visao === "fora-da-soma") preencherMotivos(d, estado.motivo ?? "");
      achar("csv").textContent = d.total.registros > 50_000 ? "Baixar CSV (primeiras 50 mil linhas)" : "Baixar CSV";
      resumoDoRamo(d);
      paginar(achar("paginas"), d.pagina, d.por_pagina, d.total.registros, (n) => {
        ir({ pagina: n === 1 ? "" : String(n) });
        achar("painel").scrollIntoView();
      });
      if (d.itens.length === 0) {
        vazio(tabela, estado.q && /(\d\D*){11}/.test(estado.q)
          ? "Nenhum contrato encontrado. Por proteção de dados, a busca não consulta números de 11 dígitos."
          : "Nenhum contrato com estes filtros. Tente menos palavras ou limpe um dos filtros.");
        return;
      }
      const legenda = `Página ${numero(d.pagina)}, com ${numero(d.itens.length)} de ${contar(d.total.registros, "registro", "registros")}`;
      tabela.replaceChildren(tabelaContratos(legenda, d.itens, visao, { corte: d.corte }));
    } catch (e) {
      if (e instanceof DOMException) return;
      nomear(undefined);
      tabela.replaceChildren();
      tabela.classList.remove("carregando");
      achar("contagem").textContent = "";
      achar("ramo-resumo").hidden = achar("paginas").hidden = true;
      falha(aviso, e, () => void abrir());
    }
  };

  const ir = (muda: Estado, modo: "push" | "replace" = "push"): void => {
    estado = ajustarFaixa({ ...estado, pagina: "", ...muda });
    gravarURL(montarBusca(estado, PADRAO), modo);
    void abrir();
  };

  abas.forEach((b, i) => {
    b.addEventListener("click", () => {
      const alvo = b.dataset.aba === "mudancas" ? "aumentos" : (b.dataset.aba ?? "todos");
      if (b.dataset.aba === "mudancas" && (aba() === "aumentos" || aba() === "reducoes")) return;
      ir({
        aba: alvo,
        motivo: "",
        prazo: "",
        ordenar: "",
        ...(alvo === "terminam-em-breve" ? { tipo: "" } : alvo !== "todos" && estado.tipo === "ata" ? { tipo: "" } : {}),
      });
    });
    b.addEventListener("keydown", (e) => {
      const passo = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
      if (passo === 0) return;
      e.preventDefault();
      const alvo = abas[(i + passo + abas.length) % abas.length];
      alvo?.focus();
      alvo?.click();
    });
  });
  subMudancas.forEach((b) => {
    b.addEventListener("click", () => {
      const alvo = b.dataset.sub ?? "aumentos";
      if (aba() === alvo) return;
      ir({ aba: alvo, ordenar: "" });
    });
  });
  subPrazos.forEach((b) => {
    b.addEventListener("click", () => {
      const p = b.dataset.prazo ?? "3";
      ir({ prazo: p === "3" ? "" : p });
    });
  });
  for (const c of campos) c.addEventListener("change", () => ir({ [c.id]: c.value }));
  q.addEventListener("input", () => {
    window.clearTimeout(relogio);
    relogio = window.setTimeout(() => ir({ q: q.value.trim() }, "replace"), 300);
  });
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    window.clearTimeout(relogio);
    ir({ q: q.value.trim() });
  });
  achar("limpar").addEventListener("click", () => {
    q.value = "";
    ir({ motivo: "", prazo: "", q: "", ramo: "", orgao: "", ano: "", forma: "", tipo: "", faixa: "", fornecedor: "", ordenar: "" });
  });
  achar("abrir-filtros").addEventListener("click", (e) => {
    const aberto = form.classList.toggle("aberto");
    (e.currentTarget as HTMLElement).setAttribute("aria-expanded", String(aberto));
  });
  window.addEventListener("popstate", () => {
    estado = ler();
    q.value = estado.q ?? "";
    void abrir();
  });

  void pedir<Filtros>("/api/v1/contratos/filtros").then((f) => {
    const por = (id: string, itens: { valor: string; nome: string }[]): void =>
      achar(id).append(...itens.map((i) => h("option", { value: i.valor }, i.nome)));
    por("ramo", f.ramos);
    por("orgao", f.orgaos);
    por("forma", f.formas ?? []);
    por("ano", f.anos.map((a) => ({ valor: String(a), nome: String(a) })));
    opcoes = f;
    refletir();
  }).catch(() => {
    // sem as opções, a busca por texto e as abas continuam funcionando
    opcoes = { ramos: [], orgaos: [], formas: [] };
    desenharAtivos();
  });
  void abrir();
}
