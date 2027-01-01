import { pedir } from "../api.ts";
import { achar, h, link, trocar } from "../dom.ts";
import { diaMes, milhoes, reais, reaisPorExtenso } from "../formato.ts";
import { apoio, avisoSistemaFaltando, conferidos, duasDatas, manchete, perguntaDoCorte, periodoPorExtenso, prazoLongo, tituloAnual, tituloOrgaos } from "../frases.ts";
import { graficoAnual } from "../partes/anual.ts";
import { falha, limpar } from "../partes/estados.ts";
import { mapaDoDinheiro } from "../partes/mapa.ts";
import { sugerir } from "../partes/sugestoes.ts";
import { dadosEmTabela, quadro } from "../partes/tabela.ts";
import type { Destaque, Home } from "../tipos.ts";

const NOMES: Record<Destaque["tipo"], string> = {
  maior_contrato: "Maior contrato do ano",
  maior_fornecedor: "Maior fornecedor do ano",
  maior_aumento: "Maior aumento desde 2016",
};

function destaques(home: Home): void {
  const onde = achar("destaques");
  onde.hidden = home.destaques.length === 0;
  onde.replaceChildren(
    ...home.destaques.map((d) =>
      h("div", { class: "destaque" },
        h("h2", {}, NOMES[d.tipo]),
        h("p", { class: "grande" }, `${d.tipo === "maior_aumento" ? "+\u00a0" : ""}${reais(d.valor)}`),
        h("p", { class: "nome" }, link(d.href, d.nome)),
        h("p", { class: "nota" }, d.texto))),
    h("p", { class: "nota destaques-nota" }, `${conferidos(home.destaques.map((d) => d.conferido_em))} `, link("/metodologia#destaques", "Como conferimos")));
}

function orgaos(home: Home): HTMLElement {
  const lista = home.orgaos;
  const ano = home.corte.ano;
  const teto = Math.max(...lista.flatMap((o) => [o.valor, o.valor_anterior]), 1);
  const pos = (v: number): string => ((v / teto) * 100).toFixed(2);
  const separadas = duasDatas(home.corte);
  const rotuloPeriodo = separadas
    ? `no mesmo período de cada sistema (${periodoPorExtenso(home.corte)})`
    : `até ${diaMes(home.corte.data)}`;
  return h("div", { class: "grafico" },
    h("h2", {}, tituloOrgaos(lista, ano)),
    h("p", { class: "nota" }, `Em milhões de reais, ${rotuloPeriodo}: ${ano - 1} (círculo vazado) e ${ano} (círculo cheio)`),
    h("ul", { class: "pares" }, ...lista.map((o) => {
      const [a, b] = [Math.min(o.valor, o.valor_anterior), Math.max(o.valor, o.valor_anterior)];
      return h("li", {},
        link(`/orgaos/${o.slug}`, o.curto),
        h("span", { class: "trilho", role: "img", "aria-label": `${ano - 1}: ${reaisPorExtenso(o.valor_anterior)}; ${ano}: ${reaisPorExtenso(o.valor)}` },
          h("i", { class: "fio", style: `left:${pos(a)}%;width:${pos(b - a)}%` }),
          h("i", { class: "antes", style: `left:${pos(o.valor_anterior)}%` }),
          h("i", { class: "agora", style: `left:${pos(o.valor)}%` })),
        h("strong", {}, milhoes(o.valor)));
    })),
    h("p", { class: "nota" }, link("/orgaos", "Ver todos os órgãos")),
    dadosEmTabela(quadro(separadas
      ? `Valor na assinatura, no mesmo período de cada sistema (${periodoPorExtenso(home.corte)}).`
      : `Valor na assinatura, de 1º de janeiro a ${diaMes(home.corte.data)} de cada ano.`,
      ["Órgão", String(ano - 1), String(ano)], lista.map((o) => [o.nome, reais(o.valor_anterior), reais(o.valor)]))));
}

/** Mostra ou tira a caixa que guarda as linhas de um texto que pode não vir. */
const guardarLugar = (id: string, sim: boolean): void => {
  const caixa = achar(id).parentElement;
  if (caixa) caixa.hidden = !sim;
};

export function iniciar(): void {
  sugerir(achar("busca"), achar<HTMLInputElement>("q"), achar("sugestoes"));
  const estado = achar("estado");
  const abrir = async (): Promise<void> => {
    try {
      const home = await pedir<Home>("/api/v1/home/resumo");
      limpar(estado);
      const pergunta = perguntaDoCorte(home.corte);
      const avisoFalta = avisoSistemaFaltando(home.corte);
      trocar(achar("periodo"), `Governo do Estado, ${periodoPorExtenso(home.corte)}`,
        pergunta !== "" && ". ", pergunta !== "" && link("/metodologia#periodo", pergunta),
        avisoFalta !== "" && " ", avisoFalta !== "" && avisoFalta);
      achar("manchete").textContent = manchete(home);
      achar("apoio").textContent = apoio(home);
      const longo = prazoLongo(home);
      achar("prazo-longo").textContent = longo;
      guardarLugar("prazo-longo", longo !== "");
      mapaDoDinheiro(achar("mapa"), home);
      destaques(home);
      achar("graficos").hidden = false;
      achar("grafico-anual").replaceChildren(graficoAnual(tituloAnual(home.anos), home.anos, home.corte));
      achar("orgaos-home").replaceChildren(orgaos(home));
    } catch (e) {
      achar("mapa").replaceChildren();
      guardarLugar("prazo-longo", false);
      falha(estado, e, () => void abrir());
    }
  };
  void abrir();
}
