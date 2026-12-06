import { renderEscaladaCusto } from "./charts/escalada-custo";
import { renderDiversidadeVencedores } from "./charts/diversidade-vencedores";
import { renderContratosTemporal } from "./charts/contratos-temporal";
import { renderConcentracaoFornecedor } from "./charts/concentracao-fornecedor";
import {
  renderFornecedorPorSegmentoGrafico,
  renderFornecedorPorSegmentoRelatorio,
  type FiltroSegmentoBusca,
} from "./charts/fornecedor-por-segmento";
import { renderQualidadeDadoOrgao } from "./charts/qualidade-dado-orgao";
import { renderVariacaoCustoModalidade } from "./charts/variacao-custo-modalidade";
import { renderAchadosHome } from "./charts/achados-home";
import { renderHomeEvolucao } from "./charts/home-evolucao";
import { renderKpisResumo } from "./charts/kpis-resumo";
import { renderPerfilFornecedores } from "./charts/perfil-fornecedores";
import { renderPerfilOrgaos } from "./charts/perfil-orgaos";
import { renderTopAditivos } from "./charts/top-aditivos";
import {
  initFiltrosGrafico,
  initFiltroAnoIntervalo,
  initFiltroSegmento,
  initFiltroBuscaTexto,
  initFiltroPeriodo,
  type FiltrosGrafico,
  type FiltroAnoIntervalo,
} from "./charts/filtros";
import { initNavbarToggle } from "./nav";
import { initCoberturaAno } from "./cobertura";
import "./style.css";

initNavbarToggle();
void initCoberturaAno();

const page = document.body.dataset.page;

if (page === "home") {
  void renderKpisResumo();
  void renderHomeEvolucao("chart-home-evolucao");
  void renderAchadosHome();
} else if (page === "serie-temporal") {
  let filtrosAtuais: FiltrosGrafico = {};
  const rerenderContratosTemporal = (): void =>
    void renderContratosTemporal(
      "chart-contratos-temporal",
      "legenda-contratos-temporal",
      "chart-sazonalidade-mensal",
      filtrosAtuais,
    );
  rerenderContratosTemporal();
  initFiltrosGrafico(
    "filtro-orgao",
    "filtro-modalidade",
    (filtros) => {
      filtrosAtuais = { ...filtrosAtuais, ...filtros };
      rerenderContratosTemporal();
    },
    { mutuamenteExclusivo: true },
  );
  initFiltroAnoIntervalo("filtro-ano-inicio", "filtro-ano-fim", (anoFiltro) => {
    filtrosAtuais = { ...filtrosAtuais, ...anoFiltro };
    rerenderContratosTemporal();
  });
} else if (page === "aditivos") {
  let filtrosAtuais: FiltrosGrafico = {};
  const rerenderAditivos = (): void => {
    void renderEscaladaCusto("chart-escalada-custo", "legenda-escalada-custo", filtrosAtuais);
    void renderVariacaoCustoModalidade(
      "chart-variacao-custo-modalidade",
      "tabela-variacao-custo-modalidade",
      "btn-ver-mais-variacao-custo-modalidade",
      "insight-variacao-custo-modalidade",
      { ano_inicio: filtrosAtuais.ano_inicio, ano_fim: filtrosAtuais.ano_fim },
    );
  };
  rerenderAditivos();
  void renderTopAditivos("tabela-top-aditivos", "btn-export-top-aditivos");
  initFiltrosGrafico("filtro-orgao", "filtro-modalidade", (filtros) => {
    filtrosAtuais = { ...filtrosAtuais, ...filtros };
    void renderEscaladaCusto("chart-escalada-custo", "legenda-escalada-custo", filtrosAtuais);
  });
  initFiltroAnoIntervalo("filtro-ano-inicio", "filtro-ano-fim", (anoFiltro) => {
    filtrosAtuais = { ...filtrosAtuais, ...anoFiltro };
    rerenderAditivos();
  });
} else if (page === "fornecedores") {
  let filtrosAtuais: FiltrosGrafico = {};
  const rerenderFornecedores = (): void => {
    void renderConcentracaoFornecedor("chart-concentracao-fornecedor", "legenda-concentracao-fornecedor", filtrosAtuais);
    void renderPerfilFornecedores("chart-perfil-fornecedores", {
      ano_inicio: filtrosAtuais.ano_inicio,
      ano_fim: filtrosAtuais.ano_fim,
    });
  };
  rerenderFornecedores();
  initFiltrosGrafico("filtro-orgao", null, (filtros) => {
    filtrosAtuais = { ...filtrosAtuais, ...filtros };
    void renderConcentracaoFornecedor("chart-concentracao-fornecedor", "legenda-concentracao-fornecedor", filtrosAtuais);
  });
  initFiltroAnoIntervalo("filtro-ano-inicio", "filtro-ano-fim", (anoFiltro) => {
    filtrosAtuais = { ...filtrosAtuais, ...anoFiltro };
    rerenderFornecedores();
  });
} else if (page === "segmentos") {
  let filtrosAtuais: FiltroSegmentoBusca = {};
  const rerenderSegmentos = (): void => {
    void renderFornecedorPorSegmentoGrafico("chart-fornecedor-por-segmento", "legenda-fornecedor-por-segmento", {
      ramo_atividade: filtrosAtuais.ramo_atividade,
      dt_inicio_de: filtrosAtuais.dt_inicio_de,
      dt_inicio_ate: filtrosAtuais.dt_inicio_ate,
    });
    void renderFornecedorPorSegmentoRelatorio(
      "tabela-fornecedor-por-segmento",
      "btn-ver-mais-fornecedor-por-segmento",
      "legenda-fornecedor-por-segmento",
      filtrosAtuais,
      "btn-export-segmentos",
    );
  };
  rerenderSegmentos();
  initFiltroSegmento("filtro-ramo", (ramo_atividade) => {
    filtrosAtuais = { ...filtrosAtuais, ramo_atividade };
    rerenderSegmentos();
  });
  initFiltroBuscaTexto("filtro-nome-fornecedor", (nm_contratado) => {
    filtrosAtuais = { ...filtrosAtuais, nm_contratado };
    void renderFornecedorPorSegmentoRelatorio(
      "tabela-fornecedor-por-segmento",
      "btn-ver-mais-fornecedor-por-segmento",
      "legenda-fornecedor-por-segmento",
      filtrosAtuais,
      "btn-export-segmentos",
    );
  });
  initFiltroPeriodo("filtro-periodo-de", "filtro-periodo-ate", (periodo) => {
    filtrosAtuais = { ...filtrosAtuais, ...periodo };
    rerenderSegmentos();
  });
} else if (page === "orgaos") {
  let filtrosAtuais: FiltrosGrafico = {};
  const rerenderOrgaos = (): void => {
    void renderDiversidadeVencedores("chart-diversidade-vencedores", filtrosAtuais);
    void renderPerfilOrgaos("chart-perfil-orgaos", "tabela-ranking-quantidade", "tabela-ranking-valor", {
      ano_inicio: filtrosAtuais.ano_inicio,
      ano_fim: filtrosAtuais.ano_fim,
    });
  };
  rerenderOrgaos();
  initFiltrosGrafico("filtro-orgao", null, (filtros) => {
    filtrosAtuais = { ...filtrosAtuais, ...filtros };
    void renderDiversidadeVencedores("chart-diversidade-vencedores", filtrosAtuais);
  });
  initFiltroAnoIntervalo("filtro-ano-inicio", "filtro-ano-fim", (anoFiltro) => {
    filtrosAtuais = { ...filtrosAtuais, ...anoFiltro };
    rerenderOrgaos();
  });
} else if (page === "qualidade") {
  const rerenderQualidade = (filtros: FiltroAnoIntervalo): void =>
    void renderQualidadeDadoOrgao(
      "tabela-qualidade-dado-orgao",
      "btn-ver-mais-qualidade-dado-orgao",
      filtros,
      "btn-export-qualidade",
    );
  rerenderQualidade({});
  initFiltroAnoIntervalo("filtro-ano-inicio", "filtro-ano-fim", rerenderQualidade);
}
