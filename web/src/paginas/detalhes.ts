// Página de um órgão, de uma empresa e de um contrato.
import { pedir } from "../api.ts";
import { achar, h, link, trocar, type Filho } from "../dom.ts";
import { comSinal, contar, data, diaMes, numero, raizCNPJ, reais, reaisExatos } from "../formato.ts";
import { comparacao, rumo, somaVariosAnos } from "../frases.ts";
import { completarAnos, graficoAnual } from "../partes/anual.ts";
import { dinheiro, foraDaSoma, motivo, naAssinatura, naSoma, tabelaContratos, tabelaFornecedores, TIPOS } from "../partes/contratos.ts";
import { carregando, falha, limpar } from "../partes/estados.ts";
import { notaDaDiferenca, pagoDaFicha, secaoExecucao } from "../partes/execucao.ts";
import { lista } from "../partes/tabela.ts";
import type { Ano, Corte, Execucao, Ficha, FornecedorResumo, OrgaoResumo, Periodo } from "../tipos.ts";

function abrirDados<T>(desenhar: (dados: T, corpo: HTMLElement) => void): void {
  const estado = achar("estado");
  const abrir = async (): Promise<void> => {
    carregando(estado, 6);
    try {
      const dados = await pedir<T>(document.body.dataset.dados ?? "");
      limpar(estado);
      desenhar(dados, achar("corpo"));
    } catch (e) {
      falha(estado, e, () => void abrir());
    }
  };
  void abrir();
}

const numeroGrande = (rotulo: string, valor: string, ...apoio: Filho[]): HTMLElement =>
  h("div", {}, h("dt", {}, rotulo), h("dd", {}, valor, apoio.length > 0 && h("small", {}, ...apoio)));

const numeroTexto = (rotulo: string, valor: Filho): HTMLElement =>
  h("div", {}, h("dt", {}, rotulo), h("dd", { class: "texto" }, valor));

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

const listaDeNomes = new Intl.ListFormat("pt-BR");

const maiuscula = (s: string): string => s.charAt(0).toUpperCase() + s.slice(1);

/** Título do gráfico: o ano de maior valor, quando há o que comparar. */
function tituloDoPico(anos: readonly Ano[], corte: Corte): string {
  const todos = completarAnos(anos, corte);
  const soma = (a: Ano): number => a.bens_e_servicos + a.obras;
  const pico = todos.reduce((m, a) => (soma(a) > soma(m) ? a : m), todos[0]!);
  return anos.length < 2 || soma(pico) <= 0 ? "Valor contratado por ano" : `O maior valor foi em ${pico.ano}: ${reais(soma(pico))}`;
}

/** Quantos registros ficam fora, com o caminho para vê-los já filtrados. */
const notaFora = (fora: number, filtros: Record<string, string>): Filho =>
  fora > 0 && h("p", { class: "nota", style: "margin-top:14px" }, `${contar(fora, "outro registro fica", "outros registros ficam")} fora das somas. `, link(foraDaSoma(filtros), "Ver quais e por quê"));

const secao = (titulo: string, ...filhos: Filho[]): HTMLElement => h("section", { class: "bloco-pagina" }, titulo !== "" && h("h2", {}, titulo), ...filhos);

export function orgao(): void {
  abrirDados<OrgaoResumo>((d, corpo) => {
    achar("apoio").textContent = d.contratos === 0
      ? "Nenhum contrato deste órgão entrou nas somas desde 2016."
      : `${contar(d.contratos, "contrato", "contratos")} desde 2016, somando ${reais(d.valor)} na assinatura. O último foi assinado em ${data(d.ultimo_contrato)}.`;
    trocar(corpo,
      h("dl", { class: "numeros" },
        noAno(d.no_ano, d.corte),
        d.mediana_no_ano !== null && numeroGrande("Contrato típico do ano", reais(d.mediana_no_ano), "Mediana: metade dos contratos vale menos, metade vale mais."),
        d.maior_contrato && numeroGrande("Maior contrato desde 2016", reais(d.maior_contrato.valor_na_soma ?? 0),
          link(d.maior_contrato.href, d.maior_contrato.numero), `, com ${d.maior_contrato.fornecedor}, em ${data(d.maior_contrato.assinatura)}.`)),
      notaFora(d.fora_da_soma, { orgao: d.slug }),
      d.anos.length > 0 && secao("", graficoAnual(tituloDoPico(d.anos, d.corte), d.anos, d.corte)),
      d.fornecedores.length > 0 && secao("Maiores fornecedores desde 2016", tabelaFornecedores("Empresas, por valor na assinatura. Pessoas físicas não aparecem.", d.fornecedores)),
      d.recentes.length > 0 && secao("Contratos recentes",
        tabelaContratos("Os 10 contratos assinados por último", d.recentes, "todos", { orgao: false }),
        h("p", {}, link(`/contratos?orgao=${d.slug}`, "Ver todos os contratos deste órgão"))));
  });
}

export function fornecedor(): void {
  abrirDados<FornecedorResumo>((d, corpo) => {
    const filiais = d.estabelecimentos > 1
      ? `Esta página junta matriz e filiais: são ${numero(d.estabelecimentos)} CNPJs com a raiz ${raizCNPJ(d.raiz_cnpj)}.`
      : `Esta página junta matriz e filiais pela raiz do CNPJ, ${raizCNPJ(d.raiz_cnpj)}. Nos dados há um CNPJ só.`;
    trocar(achar("apoio"), filiais, d.empresa_publica_estadual && h("span", { class: "marca-estado" }, "empresa pública estadual"));
    const nomes = listaDeNomes.format(d.outros_nomes.map((n) => `"${n}"`));
    trocar(corpo,
      nomes !== "" && h("p", { class: "observacao" }, `A fonte também publica contratos com esta raiz de CNPJ em nome de ${nomes}. Pode ser troca de razão social ou engano no cadastro. O site soma pelo CNPJ e mostra o nome como veio.`),
      h("dl", { class: "numeros" },
        numeroGrande("Total desde 2016", reais(d.valor), contar(d.contratos, "contrato", "contratos"),
          d.primeiro_contrato !== "" && `, o primeiro em ${data(d.primeiro_contrato)}`, "."),
        noAno(d.no_ano, d.corte),
        numeroGrande("Órgãos compradores", numero(d.qt_orgaos))),
      notaFora(d.fora_da_soma, { fornecedor: d.raiz_cnpj }),
      d.orgaos.length > 0 && secao("Para quais órgãos vende", lista("Os maiores compradores, por valor na assinatura", [
        { titulo: "Órgão", papel: "principal", celula: (o) => [link(`/orgaos/${o.slug}`, o.nome), h("span", { class: "sub so-estreito" }, contar(o.contratos, "contrato", "contratos"))] },
        { titulo: "Contratos", papel: "valor-apoio", celula: (o) => numero(o.contratos) },
        { titulo: "Valor na assinatura", papel: "valor", celula: (o) => reais(o.valor) },
      ], d.orgaos)),
      d.anos.length > 0 && secao("", graficoAnual(tituloDoPico(d.anos, d.corte), d.anos, d.corte)),
      d.recentes.length > 0 && secao("Contratos recentes",
        tabelaContratos("Os 10 contratos assinados por último", d.recentes, "todos", { fornecedor: false }),
        h("p", {}, link(`/contratos?fornecedor=${d.raiz_cnpj}`, "Ver todos os contratos desta empresa"))));
  });
}

/** A mesma tabela serve a um aditivo só e a contrato com centenas de unidades. */
function outrosRegistros(d: Ficha): Filho {
  const n = d.outros_registros.length;
  if (n === 0) return null;
  const tabela = lista("Do mais antigo ao mais novo", [
    { titulo: "Número", papel: "principal", celula: (r) => [link(r.href, r.numero),
      h("span", { class: "sub" }, `Vigência: ${data(r.inicio)} a ${data(r.fim)}`),
      h("span", { class: "sub so-estreito" }, `Assinatura: ${data(r.assinatura)}`)] },
    { titulo: "Assinatura", celula: (r) => data(r.assinatura) },
    { titulo: "Valor atual", papel: "valor-apoio", celula: (r) => dinheiro(r.valor_atual) },
    { titulo: "Valor original", papel: "valor", celula: (r) => [dinheiro(r.valor_original),
      r.valor_na_soma === null ? h("span", { class: "sub" }, "fora da soma")
        : r.valor_na_soma !== r.valor_original && h("span", { class: "sub" }, `na soma, ${reais(r.valor_na_soma)}`)] },
  ], d.outros_registros);
  return secao(n === 1 ? "Outro registro do mesmo contrato" : `Outros ${numero(n)} registros do mesmo contrato`,
    h("p", { class: "nota" }, "Podem ser renovações, aditivos com número próprio, lotes ou unidades. Reunimos por órgão, empresa, documento legal e edital, e é uma aproximação. ",
      link("/metodologia#renovacoes", "Como reunimos")),
    n <= 12 ? tabela : h("details", { class: "dados" }, h("summary", {}, "Ver todos"), tabela));
}

const NOTA_DA_SOMA: Partial<Record<Ficha["origem_valor"], string>> = {
  final: "É o valor final deste registro.",
  empenhado: "É o empenhado, lido na ficha oficial.",
  assinatura: "É o valor na assinatura, conferido na ficha oficial.",
};

const EM_CONFERENCIA = "Valor publicado, em conferência";

/** Obra lançada nos dois sistemas tem os pagamentos no registro que conta. */
function numeroPago(d: Ficha & { execucao: Execucao }): Filho {
  const outra = d.fora_das_somas;
  const p = pagoDaFicha(d);
  if (d.execucao.pago === null && outra?.codigo === "repetido" && outra.href && outra.numero) {
    return numeroTexto(p.rotulo, link(outra.href, `Na obra ${outra.numero}`));
  }
  return d.execucao.pago === null ? numeroTexto(p.rotulo, p.valor) : numeroGrande(p.rotulo, p.valor, p.nota);
}

const comExecucao = (d: Ficha): d is Ficha & { execucao: Execucao } => d.execucao !== undefined;

export function contrato(): void {
  abrirDados<Ficha>((d, corpo) => {
    const ata = d.tipo === "ata";
    const linhas: [string, Filho | Filho[]][] = [
      ["Objeto", d.objeto_completo || d.objeto],
      ["Órgão", link(`/orgaos/${d.orgao_slug}`, d.orgao)],
      ["Fornecedor", d.raiz_cnpj ? [link(`/fornecedores/${d.raiz_cnpj}`, d.fornecedor), h("small", {}, `CNPJ com raiz ${raizCNPJ(d.raiz_cnpj)}`)] : d.fornecedor],
      ["Tipo", TIPOS[d.tipo]],
      ["Ramo", [link(`/contratos?ramo=${d.ramo_slug}`, d.ramo), h("small", {}, "Classificação automática pelo texto do contrato")]],
      ["Situação na fonte", d.situacao],
      ["Assinatura", [data(d.assinatura), h("small", {}, link(`/anos/${d.assinatura.slice(0, 4)}`, `Contratos assinados em ${d.assinatura.slice(0, 4)}`))]],
      ["Início", data(d.inicio)],
      ["Fim previsto", data(d.fim)],
      ["Fim atual", d.fim_atual !== d.fim ? data(d.fim_atual) : ""],
      ["Modalidade", d.modalidade],
      ["Regime de execução", d.regime_execucao],
      ["Local", d.local_execucao],
      ["Processo", d.processo],
      ["Edital", d.edital],
      ["Sistema de origem", d.sistema],
    ];
    const conferencia = d.fora_das_somas?.codigo === "em_conferencia";
    const exato = (v: number | null): string => (v === null ? "Não informado" : reaisExatos(v));
    // Aqui não dá para dizer quanto era na assinatura.
    const incluiAlteracoes = d.leitura?.tipo === "original_alterado";
    // O original ou o atual publicado não combina com o contrato, e a soma usa o outro.
    const semOriginal = d.leitura?.tipo === "final";
    const semAtual = d.leitura?.tipo === "original_sem_final" || d.leitura?.tipo === "assinatura_sem_final";
    const nota = conferencia ? EM_CONFERENCIA : undefined;
    trocar(corpo,
      motivo(d) ? h("p", { class: "observacao" }, "Este registro não entra nas somas do site. ", motivo(d)) : null,
      d.origem_valor === "final" && !semOriginal && naSoma(d) !== null && h("p", { class: "observacao" },
        "Este registro foi encerrado e o contrato continuou em outro número. Contamos o valor final para não repetir o saldo."),
      d.leitura && h("p", { class: "observacao" }, `${d.leitura.texto.replaceAll("R$ ", "R$\u00a0")}. `, h("small", {}, `${d.leitura.fonte}, em ${data(d.leitura.data)}.`)),
      somaVariosAnos({ ...d, valor_original: naAssinatura(d) }) && h("p", { class: "observacao" },
        `O valor na assinatura é o da vigência de ${data(d.inicio)} a ${data(d.fim)}. O contrato foi prorrogado até ${data(d.fim_atual)}, e o valor atual soma todo o período.`),
      h("dl", { class: "numeros" },
        ...(ata
          ? [numeroGrande("Limite da ata", d.limite_ata === null ? "Não informado" : reaisExatos(d.limite_ata), nota ?? "É o máximo que pode ser comprado, não um gasto. Não entra nas somas."),
            comExecucao(d) && numeroPago(d)]
          : [
            numeroGrande(incluiAlteracoes || semOriginal ? "Valor original publicado" : "Valor na assinatura", exato(naAssinatura(d)), nota ?? (semOriginal && EM_CONFERENCIA)),
            numeroGrande("Valor atual", exato(d.valor_atual), nota ?? (semAtual && EM_CONFERENCIA)),
            d.diferenca !== null && numeroGrande("Diferença", d.diferenca === 0 ? "Nenhuma" : comSinal(d.diferenca),
              d.origem_valor === "assinatura" && "Do valor na assinatura até o atual. ",
              notaDaDiferenca(d)),
            comExecucao(d) && numeroPago(d),
            d.origem_valor === "assinatura" && numeroGrande("Valor original publicado", exato(d.valor_original), "Já inclui alterações feitas depois da assinatura."),
            naSoma(d) !== null && numeroGrande("Valor que entrou na soma", reaisExatos(naSoma(d) ?? 0),
              NOTA_DA_SOMA[d.origem_valor]),
          ])),
      comExecucao(d) && secaoExecucao(d),
      h("section", { class: "bloco-pagina" },
        h("dl", { class: "ficha" }, ...linhas.filter(([, v]) => v !== "" && v !== null).flatMap(([t, v]) => [h("dt", {}, t), h("dd", {}, ...[v].flat())]))),
      outrosRegistros(d),
      h("p", { class: "observacao", style: "margin-top:28px" },
        !comExecucao(d) && "Empenhos e pagamentos não estão neste site. ",
        h("a", { href: d.link_oficial }, d.detalhe_oficial ? "Ver este contrato no Portal da Transparência" : "Abrir a consulta de contratos do Portal da Transparência"),
        d.detalhe_oficial ? "." : d.texto_omitido ? ". O link não leva a este contrato, para proteger a identidade da pessoa atendida."
          : `. O link direto para obras não está disponível: procure pelo número ${d.numero}.`));
  });
}

