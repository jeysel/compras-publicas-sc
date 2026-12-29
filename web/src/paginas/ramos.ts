// Páginas /ramos e /ramos/{slug} (spec 063).
import { pedir, umPorVez } from "../api.ts";
import { achar, h, link, trocar, type Filho } from "../dom.ts";
import { contar, data, diaMes, numero, porcento, reais } from "../formato.ts";
import { comparacao, CONTA_DO_SITE, periodoPorExtenso, rumo, semPrazo, tituloAnual } from "../frases.ts";
import { graficoAnual } from "../partes/anual.ts";
import { tabelaContratos, tabelaFornecedores } from "../partes/contratos.ts";
import { carregando, falha, limpar } from "../partes/estados.ts";
import { secaoFormas } from "../partes/formas.ts";
import { lista } from "../partes/tabela.ts";
import type { BensServicos, Corte, ListaRamos, Periodo, RamoPagina } from "../tipos.ts";
import { gravarURL, lerBusca, montarBusca, type Estado } from "../url.ts";

const TODOS = "todos";
const paramAno = (ano: string): Estado => (ano === TODOS ? { todos_os_anos: "true" } : { ano });
const maiuscula = (s: string): string => s.charAt(0).toUpperCase() + s.slice(1);

function preencherAnos(sel: HTMLSelectElement, anos: number[], corte: Corte, atual: string): void {
  sel.replaceChildren(
    ...anos.map((a) => h("option", { value: a === corte.ano ? "" : a }, a === corte.ano ? `${a} (até ${data(corte.data).slice(0, 5)})` : String(a))),
    h("option", { value: TODOS }, "Todos os anos"));
  sel.value = atual;
}

export function listaRamos(): void {
  const anoSel = achar<HTMLSelectElement>("ano");
  const ordemSel = achar<HTMLSelectElement>("ordenar");
  const aviso = achar("estado");
  const tabela = achar("lista");
  const sinal = umPorVez();
  const chaves = ["ano", "ordenar"] as const;
  let estado = lerBusca(window.location.search, chaves);

  const abrir = async (): Promise<void> => {
    if (tabela.childElementCount === 0) carregando(aviso, 8);
    tabela.classList.add("carregando");
    try {
      const url = `/api/v1/ramos/lista${montarBusca({
        ...paramAno(estado.ano ?? ""),
        ordenar: estado.ordenar ?? "",
      })}`;
      const d = await pedir<ListaRamos>(url, sinal());
      limpar(aviso);
      preencherAnos(anoSel, d.anos, d.corte, estado.ano ?? "");
      ordemSel.value = estado.ordenar || "valor";
      const periodo = d.ano === 0
        ? `De 2016 a ${data(d.corte.data)}`
        : d.ano === d.corte.ano
          ? maiuscula(periodoPorExtenso(d.corte))
          : `Ano de ${d.ano}`;
      achar("periodo").textContent = periodo;
      achar("contagem").textContent = `${d.itens.length} ramos, ${contar(d.contratos, "contrato", "contratos")}, somando ${reais(d.total)} na assinatura.`;
      const comComp = d.ano !== 0;
      const colunas = [
        {
          titulo: "Ramo",
          papel: "principal" as const,
          celula: (r: ListaRamos["itens"][number]) => [
            link(`/ramos/${r.slug}`, r.nome),
            h("span", { class: "sub so-estreito" }, `${contar(r.contratos, "contrato", "contratos")}, ${porcento(r.valor, d.total)}`),
          ],
        },
        { titulo: "Contratos", papel: "valor-apoio" as const, celula: (r: ListaRamos["itens"][number]) => numero(r.contratos) },
        { titulo: "Participação", papel: "valor-apoio" as const, celula: (r: ListaRamos["itens"][number]) => porcento(r.valor, d.total) },
        ...(comComp ? [{
          titulo: d.ano === d.corte.ano ? `Mesmo período de ${d.ano - 1}` : `Em ${d.ano - 1}`,
          papel: "valor-apoio" as const,
          celula: (r: ListaRamos["itens"][number]) => {
            const p: Periodo = { contratos: r.contratos, contratos_anterior: r.contratos_anterior, valor: r.valor, valor_anterior: r.valor_anterior };
            return rumo(p) === "sem-base" ? "Sem base" : maiuscula(comparacao(p, d.ano));
          },
        }] : []),
        { titulo: "Valor na assinatura", papel: "valor" as const, celula: (r: ListaRamos["itens"][number]) => reais(r.valor) },
      ];
      tabela.replaceChildren(lista(`Os ${d.itens.length} ramos de contratação (${periodo.toLowerCase()})`, colunas, d.itens));
      tabela.classList.remove("carregando");
    } catch (e) {
      if (e instanceof DOMException) return;
      tabela.replaceChildren();
      tabela.classList.remove("carregando");
      falha(aviso, e, () => void abrir());
    }
  };

  const ir = (muda: Estado): void => {
    estado = { ...estado, ...muda };
    gravarURL(montarBusca(estado), "push");
    void abrir();
  };

  anoSel.addEventListener("change", () => ir({ ano: anoSel.value }));
  ordemSel.addEventListener("change", () => ir({ ordenar: ordemSel.value === "valor" ? "" : ordemSel.value }));
  window.addEventListener("popstate", () => {
    estado = lerBusca(window.location.search, chaves);
    void abrir();
  });
  void abrir();
}

const numeroGrande = (rotulo: string, valor: string, ...apoio: Filho[]): HTMLElement =>
  h("div", {}, h("dt", {}, rotulo), h("dd", {}, valor, apoio.length > 0 && h("small", {}, ...apoio)));

const secao = (titulo: string, ...filhos: Filho[]): HTMLElement =>
  h("section", { class: "bloco-pagina" }, titulo !== "" && h("h2", {}, titulo), ...filhos);

function noAno(p: Periodo, corte: Corte): HTMLElement {
  const ano = corte.ano;
  const base = `${contar(p.contratos, "contrato", "contratos")} até ${diaMes(corte.data)}. `;
  const antes = rumo(p) === "sem-base"
    ? `No mesmo período de ${ano - 1}, nenhum contrato entrou na soma.`
    : p.valor === 0
      ? `No mesmo período de ${ano - 1}: ${reais(p.valor_anterior)}.`
      : `${maiuscula(comparacao(p, ano))}, quando foram ${reais(p.valor_anterior)} no mesmo período.`;
  return numeroGrande(`Contratado em ${ano}`, reais(p.valor), base, antes);
}

const equivalenteNoAno = (b: BensServicos, corte: Corte): Filho =>
  b.contratos > 0 && numeroGrande(`Equivalente a 12 meses em ${corte.ano}`, reais(b.equivalente_12_meses),
    `Só bens e serviços, que somam ${reais(b.valor_na_assinatura)} na assinatura. ${CONTA_DO_SITE} ${semPrazo(b)} `, link("/metodologia#equivalente", "Como calculamos"));

export function detalheRamo(): void {
  const estado = achar("estado");
  const abrir = async (): Promise<void> => {
    carregando(estado, 6);
    try {
      const d = await pedir<RamoPagina>(document.body.dataset.dados ?? "");
      limpar(estado);
      achar("apoio").textContent =
        `${contar(d.contratos, "contrato", "contratos")} desde 2016, somando ${reais(d.valor)} na assinatura. ` +
        "O ramo vem da classificação oficial do Estado, completada pelo texto do contrato.";
      trocar(achar("corpo"),
        h("dl", { class: "numeros" },
          noAno(d.no_ano, d.corte),
          numeroGrande("Total desde 2016", reais(d.valor), contar(d.contratos, "contrato", "contratos"),
            d.primeiro_contrato !== "" && `, desde ${data(d.primeiro_contrato)}`, "."),
          d.mediana_no_ano !== null && numeroGrande("Contrato típico do ano", reais(d.mediana_no_ano), "Mediana: metade dos contratos vale menos, metade vale mais."),
          equivalenteNoAno(d.bens_e_servicos_no_ano, d.corte)),
        h("p", { style: "margin-top:16px" }, link(`/contratos?ramo=${d.slug}`, "Ver todos os contratos deste ramo")),
        d.anos.length > 0 && secao("", graficoAnual(tituloAnual(d.anos), d.anos, d.corte)),
        secaoFormas(d.formas_contratacao, { ramo: d.slug }, `Forma de contratação em ${d.nome} desde 2016`),
        d.orgaos.length > 0 && secao("Maiores órgãos desde 2016", lista("Os maiores compradores neste ramo, por valor na assinatura", [
          { titulo: "Órgão", papel: "principal", celula: (o) => [link(`/orgaos/${o.slug}`, o.nome), h("span", { class: "sub so-estreito" }, contar(o.contratos, "contrato", "contratos"))] },
          { titulo: "Contratos", papel: "valor-apoio", celula: (o) => numero(o.contratos) },
          { titulo: "Valor na assinatura", papel: "valor", celula: (o) => reais(o.valor) },
        ], d.orgaos)),
        d.fornecedores.length > 0 && secao("Maiores empresas desde 2016", tabelaFornecedores("Empresas, por valor na assinatura. Pessoas físicas não aparecem.", d.fornecedores)),
        d.maiores_no_ano.length > 0 && secao(`Maiores contratos de ${d.corte.ano}`,
          tabelaContratos(`Os 10 maiores contratos de ${d.nome} em ${d.corte.ano}`, d.maiores_no_ano, "todos", { corte: d.corte }),
          h("p", {}, link(`/contratos?ramo=${d.slug}&ano=${d.corte.ano}&ordenar=maior`, `Ver todos os contratos deste ramo em ${d.corte.ano}`))));
    } catch (e) {
      falha(estado, e, () => void abrir());
    }
  };
  void abrir();
}
