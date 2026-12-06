import type { components } from "../api-types";

type Orgao = components["schemas"]["Orgao"];
type Modalidade = components["schemas"]["Modalidade"];
type AnosDisponiveis = components["schemas"]["AnosDisponiveis"];

export interface FiltrosGrafico {
  cod_unidade_gestora?: string;
  nm_modalidade?: string;
  ano_inicio?: string;
  ano_fim?: string;
}

async function popularOrgaos(select: HTMLSelectElement): Promise<void> {
  const resposta = await fetch("/api/v1/orgaos");
  if (!resposta.ok) return;
  const orgaos = (await resposta.json()) as Orgao[];
  for (const orgao of orgaos) {
    const option = document.createElement("option");
    option.value = orgao.cod_unidade_gestora;
    option.textContent = orgao.nm_unidade_gestora;
    select.append(option);
  }
}

export async function popularOrgaosPorId(selectId: string): Promise<void> {
  const select = document.getElementById(selectId) as HTMLSelectElement | null;
  if (select !== null) await popularOrgaos(select);
}

async function popularModalidades(select: HTMLSelectElement): Promise<void> {
  const resposta = await fetch("/api/v1/modalidades");
  if (!resposta.ok) return;
  const modalidades = (await resposta.json()) as Modalidade[];
  for (const modalidade of modalidades) {
    const option = document.createElement("option");
    option.value = modalidade.nm_modalidade;
    option.textContent = modalidade.nm_modalidade;
    select.append(option);
  }
}

export async function popularModalidadesPorId(selectId: string): Promise<void> {
  const select = document.getElementById(selectId) as HTMLSelectElement | null;
  if (select !== null) await popularModalidades(select);
}

interface OpcoesFiltrosGrafico {
  // mart_contratos_temporal só tem recorte pré-agregado de uma dimensão por vez
  // (Geral | Órgão | Modalidade, ver mart_contratos_temporal.sql) — não existe
  // recorte "Órgão + Modalidade" combinado. Nessa mart, escolher um filtro
  // precisa limpar o outro; nas demais (grão de contrato), os dois combinam.
  mutuamenteExclusivo?: boolean;
}

// Popula os <select> de órgão/modalidade (options além do "Todos" inicial, já no HTML)
// e dispara onChange com os filtros atuais a cada troca de seleção. Estado do filtro
// não persiste entre navegações — cada carga de página volta para "Todos".
export function initFiltrosGrafico(
  orgaoSelectId: string,
  modalidadeSelectId: string | null,
  onChange: (filtros: FiltrosGrafico) => void,
  opcoes: OpcoesFiltrosGrafico = {},
): void {
  const orgaoSelect = document.getElementById(orgaoSelectId) as HTMLSelectElement | null;
  if (orgaoSelect === null) return;
  const modalidadeSelect =
    modalidadeSelectId === null ? null : (document.getElementById(modalidadeSelectId) as HTMLSelectElement | null);

  void popularOrgaos(orgaoSelect);
  if (modalidadeSelect !== null) void popularModalidades(modalidadeSelect);

  const disparar = (): void => {
    onChange({
      cod_unidade_gestora: orgaoSelect.value || undefined,
      nm_modalidade: modalidadeSelect?.value || undefined,
    });
  };

  orgaoSelect.addEventListener("change", () => {
    if (opcoes.mutuamenteExclusivo && orgaoSelect.value && modalidadeSelect) modalidadeSelect.value = "";
    disparar();
  });
  modalidadeSelect?.addEventListener("change", () => {
    if (opcoes.mutuamenteExclusivo && modalidadeSelect.value) orgaoSelect.value = "";
    disparar();
  });
}

// Intervalo real de ano_assinatura (fct_contratos), buscado do backend em vez de
// hardcoded — um range fixo fica desatualizado tanto pra trás (dado anterior ao
// início do range) quanto pra frente (anos futuros sem dado real na lista).
async function popularAnos(select: HTMLSelectElement): Promise<void> {
  const resposta = await fetch("/api/v1/anos-disponiveis");
  if (!resposta.ok) return;
  const { ano_min, ano_max } = (await resposta.json()) as AnosDisponiveis;
  for (let ano = ano_max; ano >= ano_min; ano--) {
    const option = document.createElement("option");
    option.value = String(ano);
    option.textContent = String(ano);
    select.append(option);
  }
}

export async function popularAnosPorId(selectId: string): Promise<void> {
  const select = document.getElementById(selectId) as HTMLSelectElement | null;
  if (select !== null) await popularAnos(select);
}

interface RamoItem {
  ramo_atividade: string;
  qt_contratos: number;
  vl_total_atual: string | number;
}

let ramosCache: Promise<RamoItem[]> | null = null;

export async function carregarRamos(): Promise<RamoItem[]> {
  if (ramosCache === null) {
    ramosCache = fetch("/api/v1/ramos").then(async (res) => {
      if (!res.ok) return [];
      return (await res.json()) as RamoItem[];
    });
  }
  return ramosCache;
}

export async function popularRamos(selectId: string): Promise<void> {
  const select = document.getElementById(selectId) as HTMLSelectElement | null;
  if (select === null) return;
  const ramos = await carregarRamos();
  for (const item of ramos) {
    const option = document.createElement("option");
    option.value = item.ramo_atividade;
    option.textContent = `${item.ramo_atividade} (${item.qt_contratos.toLocaleString("pt-BR")})`;
    select.append(option);
  }
}

// Dropdown de segmento (ramo_atividade) — usado em rotas legadas onde as
// opções já vêm no HTML ou populadas via popularRamos().
export function initFiltroSegmento(selectId: string, onChange: (ramoAtividade: string | undefined) => void): void {
  const select = document.getElementById(selectId) as HTMLSelectElement | null;
  if (select === null) return;
  select.addEventListener("change", () => onChange(select.value || undefined));
}

// Busca por texto livre (ex.: nome de fornecedor) — primeiro input de texto livre do
// projeto (spec 031); debounce evita disparar um fetch a cada tecla digitada.
export function initFiltroBuscaTexto(
  inputId: string,
  onChange: (valor: string | undefined) => void,
  debounceMs = 300,
): void {
  const input = document.getElementById(inputId) as HTMLInputElement | null;
  if (input === null) return;
  let timer: ReturnType<typeof setTimeout> | undefined;
  input.addEventListener("input", () => {
    if (timer !== undefined) clearTimeout(timer);
    timer = setTimeout(() => {
      onChange(input.value.trim() || undefined);
    }, debounceMs);
  });
}

export interface FiltroAnoIntervalo {
  ano_inicio?: string;
  ano_fim?: string;
}

// Par "Ano Inicial"/"Ano Final" (ano_inicio/ano_fim) — reutilizado pelos 4 endpoints
// que suportam intervalo. Estado inicial sem filtro = mostra tudo, como os demais filtros.
export function initFiltroAnoIntervalo(
  inicioSelectId: string,
  fimSelectId: string,
  onChange: (filtro: FiltroAnoIntervalo) => void,
): void {
  const inicioSelect = document.getElementById(inicioSelectId) as HTMLSelectElement | null;
  const fimSelect = document.getElementById(fimSelectId) as HTMLSelectElement | null;
  if (inicioSelect === null || fimSelect === null) return;
  void popularAnos(inicioSelect);
  void popularAnos(fimSelect);

  const disparar = (): void => {
    onChange({
      ano_inicio: inicioSelect.value || undefined,
      ano_fim: fimSelect.value || undefined,
    });
  };
  inicioSelect.addEventListener("change", disparar);
  fimSelect.addEventListener("change", disparar);
}

export interface FiltroPeriodo {
  dt_inicio_de?: string;
  dt_inicio_ate?: string;
}

// Par "A partir de"/"Até" (dt_inicio_de/dt_inicio_ate) — inputs type="date" (não select de
// ano como initFiltroAnoIntervalo, primeiro date picker do projeto). Filtra por dt_inicio
// apenas (não sobreposição de período — decisão consciente, spec 031); contratos com
// dt_inicio nulo sempre aparecem, o filtro é aplicado inteiramente no backend.
export function initFiltroPeriodo(
  deInputId: string,
  ateInputId: string,
  onChange: (filtro: FiltroPeriodo) => void,
): void {
  const deInput = document.getElementById(deInputId) as HTMLInputElement | null;
  const ateInput = document.getElementById(ateInputId) as HTMLInputElement | null;
  if (deInput === null || ateInput === null) return;

  const disparar = (): void => {
    onChange({
      dt_inicio_de: deInput.value || undefined,
      dt_inicio_ate: ateInput.value || undefined,
    });
  };
  deInput.addEventListener("change", disparar);
  ateInput.addEventListener("change", disparar);
}
