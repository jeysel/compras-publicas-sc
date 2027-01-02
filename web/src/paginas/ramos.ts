// Página /ramos (spec 063). A de cada ramo sai pronta do servidor (spec 072).
import { pedir, umPorVez } from "../api.ts";
import { achar, h, link } from "../dom.ts";
import { contar, numero, porcento, reais } from "../formato.ts";
import { anoIncompleto, comparacao, periodoPorExtenso, periodoTotal, nomeDoAno, rumo } from "../frases.ts";
import { carregando, falha, limpar, ocupar } from "../partes/estados.ts";
import { lista } from "../partes/tabela.ts";
import type { Corte, ListaRamos, Periodo } from "../tipos.ts";
import { gravarURL, lerBusca, montarBusca, type Estado } from "../url.ts";

const TODOS = "todos";
const paramAno = (ano: string): Estado => (ano === TODOS ? { todos_os_anos: "true" } : { ano });
const maiuscula = (s: string): string => s.charAt(0).toUpperCase() + s.slice(1);

function preencherAnos(sel: HTMLSelectElement, anos: number[], corte: Corte, atual: string): void {
  sel.replaceChildren(
    ...anos.map((a) => h("option", { value: a === corte.ano ? "" : a }, nomeDoAno(a, corte))),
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
    ocupar(tabela, true);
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
        ? periodoTotal(d.corte)
        : anoIncompleto(d.ano, d.corte)
          ? maiuscula(periodoPorExtenso(d.corte, d.ano))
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
          titulo: anoIncompleto(d.ano, d.corte) ? `Mesmo período de ${d.ano - 1}` : `Em ${d.ano - 1}`,
          papel: "valor-apoio" as const,
          celula: (r: ListaRamos["itens"][number]) => {
            const p: Periodo = { contratos: r.contratos, contratos_anterior: r.contratos_anterior, valor: r.valor, valor_anterior: r.valor_anterior };
            return rumo(p) === "sem-base" ? "Sem base" : maiuscula(comparacao(p, d.ano));
          },
        }] : []),
        { titulo: "Valor na assinatura", papel: "valor" as const, celula: (r: ListaRamos["itens"][number]) => reais(r.valor) },
      ];
      tabela.replaceChildren(lista(`Os ${d.itens.length} ramos de contratação (${periodo.toLowerCase()})`, colunas, d.itens));
      ocupar(tabela, false);
    } catch (e) {
      if (e instanceof DOMException) return;
      tabela.replaceChildren();
      ocupar(tabela, false);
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
