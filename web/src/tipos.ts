// Nomes curtos para os tipos gerados do OpenAPI (npm run generate-types).
import type { components } from "./api-types.ts";

type S = components["schemas"];

export type AlteracoesAno = S["AlteracoesAno"];
export type AlteracoesFicha = S["AlteracoesFicha"];
export type Ano = S["Ano"];
export type Bloco = S["Bloco"];
export type Busca = S["Busca"];
export type Contrato = S["Contrato"];
export type ContaAssinatura = S["ContaAssinatura"];
export type Corte = S["Corte"] & { sistema_sem_ano?: string };
export type Destaque = S["Destaque"];
export type DistribuicaoPrazo = S["DistribuicaoPrazo"];
export type Execucao = S["Execucao"];
export type ExecucaoAno = S["ExecucaoAno"];
export type Ficha = S["Ficha"];
export type Filtros = S["Filtros"];
export type FornecedorValor = S["FornecedorValor"];
export type Home = S["Home"];
export type ListaContratos = S["ListaContratos"];
export type ListaFornecedores = S["ListaFornecedores"];
export type ListaOrgaos = S["ListaOrgaos"];
export type ListaRamos = S["ListaRamos"];
export type Metodologia = S["Metodologia"];
export type Motivo = S["Motivo"];
export type OrgaoHome = S["OrgaoHome"];
export type Pago = S["Pago"];
export type ParcelaAno = S["ParcelaAno"];
export type ParcelaDistribuicao = S["ParcelaDistribuicao"];
export type Periodo = S["Periodo"];
export type RamoLinha = S["RamoLinha"];
export type RamoResumo = S["RamoResumo"];
export type SemDivisaoMotivo = S["SemDivisaoMotivo"];
