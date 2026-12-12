import type { components } from "../api-types";

type ContratosTemporal = components["schemas"]["ContratosTemporal"];

/** Soma `vl_total_atual` por ano de assinatura, só do recorte "Geral".
 *
 * mart_contratos_temporal traz os mesmos contratos em três recortes (Geral,
 * Órgão e Modalidade): somar todos triplica o valor (spec 045). O filtro fica
 * aqui mesmo com a API filtrando, para o gráfico não depender dela. */
export function somarValorPorAno(
  linhas: Pick<ContratosTemporal, "tp_recorte" | "ano_assinatura" | "vl_total_atual">[],
): Map<number, number> {
  const porAno = new Map<number, number>();
  for (const item of linhas) {
    if (item.tp_recorte !== "Geral") continue;
    const atual = porAno.get(item.ano_assinatura) ?? 0;
    porAno.set(item.ano_assinatura, atual + Number(item.vl_total_atual ?? 0));
  }
  return porAno;
}
