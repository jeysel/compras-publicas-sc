// Tabela de forma de contratação compartilhada por ano, órgão e ramo (spec 063).
import { h, link, type Filho } from "../dom.ts";
import { contar, numero, porcento, reais } from "../formato.ts";
import type { FormaValor } from "../tipos.ts";
import { montarBusca, type Estado } from "../url.ts";
import { lista } from "./tabela.ts";

export const AVISO_FORMA_CONTRATACAO =
  "Dispensa e inexigibilidade são previstas em lei. A forma de contratação, sozinha, não indica irregularidade.";

export const AVISO_OBRAS_SEM_FORMA =
  "As obras vêm de um sistema que não informa a forma de contratação.";

export function secaoFormas(
  formas: readonly FormaValor[],
  filtrosBase: Estado,
  legenda = "Contratos e valor na assinatura por grupo de forma de contratação",
): Filho {
  if (formas.length === 0) return null;
  const ordenadas = [
    ...formas.filter((f) => f.slug !== "nao-informado"),
    ...formas.filter((f) => f.slug === "nao-informado"),
  ];
  const temObrasSemForma = ordenadas.some((f) => f.slug === "nao-informado" && f.tem_obras);
  const totalValor = ordenadas.reduce((s, f) => s + f.valor, 0);
  return h("section", { class: "bloco-pagina" },
    h("h2", {}, "Forma de contratação"),
    h("p", { class: "nota" },
      `${AVISO_FORMA_CONTRATACAO} `,
      temObrasSemForma ? `${AVISO_OBRAS_SEM_FORMA} ` : "",
      link("/metodologia#forma-de-contratacao", "Entenda os grupos")),
    lista(legenda, [
      {
        titulo: "Forma de contratação",
        papel: "principal",
        celula: (f) => [
          link(`/contratos${montarBusca({ ...filtrosBase, forma: f.slug })}`, f.forma),
          h("span", { class: "sub so-estreito" }, `${contar(f.contratos, "contrato", "contratos")}, ${porcento(f.valor, totalValor)}`),
        ],
      },
      { titulo: "Contratos", papel: "valor-apoio", celula: (f) => numero(f.contratos) },
      { titulo: "Participação", papel: "valor-apoio", celula: (f) => porcento(f.valor, totalValor) },
      { titulo: "Valor na assinatura", papel: "valor", celula: (f) => reais(f.valor) },
    ], ordenadas));
}
