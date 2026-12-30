import { h, link } from "../dom.ts";
import { contar, numero, porcento, reais, reaisCurto, reaisPorExtenso } from "../formato.ts";
import { comPeriodo, tituloMapa } from "../frases.ts";
import { larguraCortada, montarMapa } from "../mapa.ts";
import type { Bloco, Home } from "../tipos.ts";
import { legenda } from "./anual.ts";
import { FAIXAS as NOMES_DAS_FAIXAS } from "./contratos.ts";
import { dadosEmTabela, quadro } from "./tabela.ts";

const FAIXAS = [
  { chave: "de-1-a-10-milhoes", texto: "de R$\u00a01\u00a0milhão a R$\u00a010\u00a0milhões" },
  { chave: "de-100-mil-a-1-milhao", texto: "de R$\u00a0100\u00a0mil a R$\u00a01\u00a0milhão" },
  { chave: "ate-100-mil", texto: "de até R$\u00a0100\u00a0mil" },
] as const;

const emPe = window.matchMedia("(max-width: 680px)");

/** No celular, encosta a vírgula no nome do órgão cortado. O texto fica inteiro para o leitor de tela. */
function encostarOrgao(detalhe: HTMLElement): void {
  const orgao = detalhe.querySelector<HTMLElement>(".mapa-orgao");
  const texto = orgao?.firstChild;
  if (!orgao || !(texto instanceof Text)) return;
  orgao.style.maxWidth = "";
  if (!emPe.matches || orgao.scrollWidth <= orgao.clientWidth) return;
  const trecho = document.createRange();
  trecho.setStart(texto, 0);
  const larguras = Array.from(texto.data, (_, k) => {
    trecho.setEnd(texto, k + 1);
    return trecho.getBoundingClientRect().width;
  });
  const lapis = document.createElement("canvas").getContext("2d");
  if (!lapis) return;
  const { fontWeight, fontSize, fontFamily } = getComputedStyle(orgao);
  lapis.font = `${fontWeight} ${fontSize} ${fontFamily}`;
  // Meio pixel de folga para o arredondamento não cortar mais uma letra.
  orgao.style.maxWidth = `${larguraCortada(texto.data, larguras, lapis.measureText("…").width, orgao.getBoundingClientRect().width) + 0.5}px`;
}

export function mapaDoDinheiro(onde: HTMLElement, home: Home): void {
  const grandes = home.grandes;
  const faixas = FAIXAS.map((f) => {
    const dado = home.faixas.find((x) => x.chave === f.chave);
    return { ...f, contratos: dado?.contratos ?? 0, valor: dado?.valor ?? 0 };
  });
  const pequenos = faixas[2]!;
  const detalhe = h("p", { class: "mapa-detalhe", "aria-live": "polite" });
  // `base` é o bloco que volta quando o mouse sai; `preso` impede que passar por cima de outro troque.
  let base = 0;
  let preso = false;

  const marcar = (): void => blocos.forEach((el, k) => el.setAttribute("aria-pressed", String(preso && k === base)));
  const mostrar = (i: number): void => {
    const b = grandes[i];
    if (!b) return;
    blocos.forEach((el, k) => {
      el.toggleAttribute("data-ativo", k === i);
      el.tabIndex = k === i ? 0 : -1;
    });
    // O valor vem primeiro: no celular, um nome comprido é cortado no fim.
    detalhe.replaceChildren(
      h("strong", {}, `${reaisPorExtenso(b.valor)}: ${b.fornecedor.replace(/\.$/, "")}.`), " ",
      h("span", { class: "mapa-objeto" }, b.objeto.replace(/[.\s]+$/, "").replace(/([^…])$/, "$1.")), " ",
      h("span", { class: "mapa-origem" }, h("span", { class: "mapa-orgao" }, b.orgao), ", contrato ", h("span", { class: "junto" }, link(b.href, b.numero), ".")));
    encostarOrgao(detalhe);
  };

  const blocos = grandes.map((b: Bloco, i) =>
    h("button", {
      type: "button",
      class: `bloco ${b.obra ? "cor-obras" : "cor-bens"}`,
      "aria-label": `${b.fornecedor}, ${reaisPorExtenso(b.valor)}, ${b.obra ? "obra" : "bens e serviços"}`,
      "aria-pressed": "false",
      mouseenter: () => {
        if (!preso) mostrar(i);
      },
      focus: () => mostrar(i),
      click: () => {
        preso = !(preso && base === i);
        base = i;
        marcar();
        mostrar(i);
      },
      keydown: (e) => andar(e as KeyboardEvent, i),
    }, h("strong", {}, b.curto), h("span", {}, reaisCurto(b.valor))));

  // Um ponto só de parada no Tab; as setas andam entre os blocos.
  const andar = (e: KeyboardEvent, i: number): void => {
    const passo = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
    const alvo = e.key === "Home" ? 0 : e.key === "End" ? blocos.length - 1 : passo === undefined ? undefined : i + passo;
    if (alvo === undefined || blocos[alvo] === undefined) return;
    e.preventDefault();
    base = alvo;
    marcar();
    blocos[alvo].focus();
  };
  document.addEventListener("keydown", (e) => {
    if (e.key !== "Escape" || !preso) return;
    preso = false;
    marcar();
  });

  const naLista = (faixa: string): string => `/contratos?ano=${home.corte.ano}&faixa=${faixa}`;
  // O texto some quando não cabe; o nome acessível fica.
  const tiras = faixas.map((f, i) => {
    const quantos = i === 0 ? `${contar(f.contratos, "contrato", "contratos")} ${f.texto}` : `${numero(f.contratos)} ${f.texto}`;
    return h("a", { href: naLista(f.chave), class: `mapa-faixa${i === 0 ? " maior" : ""}`, "aria-label": `${quantos} ${reaisPorExtenso(f.valor)}. Ver em lista` },
      h("strong", {}, quantos),
      h("span", {}, reaisPorExtenso(f.valor)));
  });
  tiras.forEach((el, i) => {
    el.hidden = faixas[i]!.contratos === 0;
  });

  const mapa = h("div", {
    class: "mapa", role: "group", "aria-label": "Contratos de R$ 10 milhões ou mais, do maior para o menor. Use as setas para andar.",
    mouseleave: () => mostrar(base),
  }, ...blocos, ...tiras);

  const desenhar = (): void => {
    const { clientWidth: l, clientHeight: a } = mapa;
    const m = montarMapa(grandes.map((b) => b.valor), faixas.map((f) => f.valor), l, a, emPe.matches);
    const por = (el: HTMLElement, r: { x: number; y: number; largura: number; altura: number }): void => {
      el.style.cssText = `left:${r.x}%;top:${r.y}%;width:${r.largura}%;height:${r.altura}%`;
    };
    m.blocos.forEach((r, i) => por(blocos[i]!, r));
    m.faixas.forEach((r, i) => por(tiras[i]!, r));
    // Nome e valor só aparecem quando cabem inteiros.
    for (const el of [...blocos, ...tiras]) {
      el.classList.remove("sem-texto");
      for (const f of el.children) (f as HTMLElement).hidden = false;
    }
    const cabe = [...blocos, ...tiras].map((el) => el.scrollWidth <= el.clientWidth && el.scrollHeight <= el.clientHeight);
    [...blocos, ...tiras].forEach((el, i) => {
      for (const f of el.children) (f as HTMLElement).hidden = !cabe[i];
      el.classList.toggle("sem-texto", !cabe[i]);
      el.classList.toggle("fina", el.classList.contains("mapa-faixa") && el.clientHeight < 24);
    });
    encostarOrgao(detalhe);
  };

  const partePequenos = `${porcento(pequenos.contratos, home.total.contratos)} dos contratos e ${porcento(pequenos.valor, home.total.valor)} do valor`;
  onde.replaceChildren(
    h("div", { class: "mapa-topo" }, h("h2", {}, tituloMapa(home)), legenda()),
    h("p", { class: "nota" }, "Cada bloco colorido é um contrato de R$\u00a010\u00a0milhões ou mais, com área proporcional ao valor na assinatura. " +
      `A faixa fina na base reúne ${numero(pequenos.contratos)} contratos de até R$\u00a0100\u00a0mil: são ${partePequenos}.${grandes.length > 0 ? " Escolha um bloco para ver o contrato." : ""}`),
    mapa, detalhe,
    h("p", { class: "nota" }, link(`/contratos?ano=${home.corte.ano}&ordenar=maior`, "Ver em lista")),
    dadosEmTabela(quadro(`${comPeriodo(`Contratos de ${home.corte.ano} por faixa de valor`, home.corte)}.`,
      ["Faixa", "Contratos", "Valor na assinatura", "Parte do valor"],
      [...home.faixas].reverse().map((f) => [
        link(naLista(f.chave), NOMES_DAS_FAIXAS[f.chave] ?? f.chave),
        numero(f.contratos), reais(f.valor), porcento(f.valor, home.total.valor)]))));
  // No celular o detalhe vem antes do mapa, também para o teclado e o leitor de tela.
  const posicionar = (): void => (emPe.matches ? mapa.before(detalhe) : mapa.after(detalhe));
  posicionar();
  detalhe.hidden = grandes.length === 0;
  emPe.addEventListener("change", posicionar);
  desenhar();
  mostrar(0);
  new ResizeObserver(desenhar).observe(mapa);
  void document.fonts.ready.then(desenhar);
}
