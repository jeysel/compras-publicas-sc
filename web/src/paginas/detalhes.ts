// Página de um contrato. As da empresa, do órgão, do ramo e do ano saem prontas do servidor (specs 070 e 072).
import { pedir } from "../api.ts";
import { achar, h, link, trocar, type Filho } from "../dom.ts";
import { comSinal, data, numero, raizCNPJ, reais, reaisExatos } from "../formato.ts";
import { CONTA_DO_SITE, duracao, origemDoRamo, publicadoComAlteracoes, recadastroAbsorveLeitura, rotuloValorPrincipal, somaVariosAnos, vigencia } from "../frases.ts";
import { comoChegamos } from "../partes/assinatura.ts";
import { dinheiro, motivo, naSoma, TIPOS } from "../partes/contratos.ts";
import { carregando, falha, limpar } from "../partes/estados.ts";
import { notaDaDiferenca, pagoDaFicha, secaoExecucao } from "../partes/execucao.ts";
import { lista } from "../partes/tabela.ts";
import { topoContrato } from "../partes/topo-contrato.ts";
import type { Execucao, Ficha } from "../tipos.ts";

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

const secao = (titulo: string, ...filhos: Filho[]): HTMLElement => h("section", { class: "bloco-pagina" }, titulo !== "" && h("h2", {}, titulo), ...filhos);

/** A mesma tabela serve a um aditivo só e a contrato com centenas de unidades. */
function outrosRegistros(d: Ficha): Filho {
  const n = d.outros_registros.length;
  if (n === 0) return null;
  const tabela = lista("Do mais antigo ao mais novo", [
    { titulo: "Número", papel: "principal", celula: (r) => [link(r.href, r.numero),
      h("span", { class: "sub" }, `Vigência: ${data(r.inicio)} a ${data(r.fim)}`),
      h("span", { class: "sub so-estreito" }, `Assinatura: ${data(r.assinatura)}`)] },
    { titulo: "Assinatura", celula: (r) => data(r.assinatura) },
    { titulo: "Valor atualizado", papel: "valor-apoio", celula: (r) => dinheiro(r.valor_atual) },
    { titulo: "Valor na assinatura", papel: "valor", celula: (r) => [dinheiro(r.valor_na_assinatura),
      r.valor_na_soma === null ? h("span", { class: "sub" }, "fora da soma")
        : r.valor_na_soma !== r.valor_na_assinatura && h("span", { class: "sub" }, `na soma, ${reais(r.valor_na_soma)}`)] },
  ], d.outros_registros);
  return secao(n === 1 ? "Outro registro do mesmo contrato" : `Outros ${numero(n)} registros do mesmo contrato`,
    h("p", { class: "nota" }, "Podem ser renovações, aditivos com número próprio, lotes ou unidades. Reunimos por órgão, empresa, documento legal e edital, e é uma aproximação. ",
      link("/metodologia#renovacoes", "Como reunimos")),
    n <= 12 ? tabela : h("details", { class: "dados" }, h("summary", {}, "Ver todos"), tabela));
}

const NOTA_DA_SOMA: Partial<Record<Ficha["origem_valor"], string>> = {
  final: "É o valor final deste registro.",
  empenhado: "É o empenhado, lido na ficha oficial.",
};

const NOVA_LEI = "Assinado pela nova Lei de Licitações (14.133/2021), que permite prazo inicial de até 5 anos e prorrogação até 10 em serviços e fornecimentos contínuos.";

const EM_CONFERENCIA = "Valor publicado, em conferência";

/** Obra lançada nos dois sistemas ou contrato que mudou de unidade tem os pagamentos no registro que conta. */
function numeroPago(d: Ficha & { execucao: Execucao }): Filho {
  const outra = d.fora_das_somas;
  const p = pagoDaFicha(d);
  if (d.execucao.pago === null && outra?.href && outra.numero) {
    if (outra.codigo === "repetido") return numeroTexto(p.rotulo, link(outra.href, `Na obra ${outra.numero}`));
    if (outra.codigo === "mudou_unidade" || outra.codigo === "outro_numero") return numeroTexto(p.rotulo, link(outra.href, `No registro ${outra.numero}`));
  }
  const notas = [p.nota, d.aviso_pagamento].filter(Boolean).join(" ");
  return d.execucao.pago === null
    ? (notas ? numeroGrande(p.rotulo, p.valor, notas) : numeroTexto(p.rotulo, p.valor))
    : numeroGrande(p.rotulo, p.valor, notas);
}

const comExecucao = (d: Ficha): d is Ficha & { execucao: Execucao } => d.execucao !== undefined;

export function contrato(): void {
  abrirDados<Ficha>((d, corpo) => {
    trocar(achar("resumo-topo"), ...topoContrato(d));
    const ata = d.tipo === "ata";
    const prazo = vigencia(d);
    const semConfirmar = prazo === "" && d.fim !== "";
    const renovacaoPeriodo = d.origem_valor_cadeia === "renovacao_periodo_novo" && Boolean(d.inicio_periodo_novo) && Boolean(d.fim_periodo_novo);
    const prazoPortal = renovacaoPeriodo && d.inicio && d.fim ? duracao(d.inicio, d.fim) : "";
    const linhaVigencia: Filho | Filho[] = renovacaoPeriodo
      ? [prazo, h("small", {}, prazoPortal !== "" ? `Prazo publicado pelo portal: ${prazoPortal}, de ${data(d.inicio)} a ${data(d.fim)}.` : `Prazo publicado pelo portal: de ${data(d.inicio)} a ${data(d.fim)}.`)]
      : prazo !== "" ? prazo : semConfirmar ? ["Prazo não confirmado", h("small", {},
        `A fonte publica de ${data(d.inicio)} a ${data(d.fim)}, mas esse fim pode já incluir prorrogações.`)] : "";
    const linhas: [string, Filho | Filho[]][] = [
      ["CNPJ (raiz)", !d.pessoa_fisica && d.raiz_cnpj ? raizCNPJ(d.raiz_cnpj) : ""],
      ["Tipo", TIPOS[d.tipo]],
      ["Ramo", [link(`/ramos/${d.ramo_slug}`, d.ramo), h("small", {}, origemDoRamo(d))]],
      ["Situação na fonte", d.situacao],
      ["Assinatura", [data(d.assinatura), h("small", {}, link(`/anos/${d.assinatura.slice(0, 4)}`, `Contratos assinados em ${d.assinatura.slice(0, 4)}`))]],
      ["Vigência na assinatura", linhaVigencia],
      ["Início", prazo === "" && !semConfirmar ? data(d.inicio) : ""],
      ["Fim atual", d.fim_atual !== (d.fim_na_assinatura || d.fim) ? data(d.fim_atual) : ""],
      ["Modalidade", d.modalidade],
      ["Regime de execução", d.regime_execucao],
      ["Local", d.local_execucao],
      ["Processo", d.processo],
      ["Edital", d.edital],
      ["Sistema de origem", d.sistema],
    ];
    const conferencia = d.fora_das_somas?.codigo === "em_conferencia";
    const exato = (v: number | null): string => (v === null ? "Não informado" : reaisExatos(v));
    // O original ou o atual publicado não combina com o contrato, e a soma usa o outro.
    const semOriginal = d.leitura?.tipo === "final";
    const semAtual = d.leitura?.tipo === "original_sem_final" || d.leitura?.tipo === "assinatura_sem_final";
    const absorveLeitura = recadastroAbsorveLeitura(d);
    const nota = conferencia ? EM_CONFERENCIA : undefined;
    trocar(corpo,
      motivo(d) ? h("p", { class: "observacao aviso-fora" }, h("strong", {}, "Fora da soma."), " Este registro não entra nas somas do site. ", motivo(d)) : null,
      d.origem_valor_cadeia === "renovacao_periodo_novo" && d.origem_unidade
        ? h("p", { class: "observacao" },
          `Renovação cadastrada com o valor de todo o contrato. Contamos só o período novo, de ${data(d.inicio_periodo_novo ?? "")} a ${data(d.fim_periodo_novo ?? "")}. O portal publica ${exato(d.valor_original)} como valor original. Primeiro cadastro: `,
          link(d.origem_unidade.href, d.origem_unidade.numero),
          ".")
        : d.recadastrado && d.origem_unidade
          ? h("p", { class: "observacao" },
            "Este contrato foi recadastrado com outro número. Contamos o valor do primeiro cadastro (",
            link(d.origem_unidade.href, d.origem_unidade.numero),
            absorveLeitura && d.leitura
              ? `). O cadastro atual publica ${exato(d.valor_original)} como valor original, que já inclui alterações posteriores à assinatura. `
              : ").",
            absorveLeitura && d.leitura && h("small", {}, `${d.leitura.fonte}, em ${data(d.leitura.data)}.`))
        : d.origem_valor_cadeia === "primeiro_cadastro" && d.origem_unidade
          ? h("p", { class: "observacao" },
            "Valor do primeiro cadastro deste contrato, na unidade anterior (",
            link(d.origem_unidade.href, d.origem_unidade.numero),
            `). O cadastro atual publica ${exato(d.valor_original)} como valor original.`)
          : d.origem_valor_cadeia === "maior_cadastro"
            ? h("p", { class: "observacao" },
              "O primeiro cadastro deste contrato tem um valor bem menor. Usamos o maior valor cadastrado, que pode incluir renovações.",
              ...(d.origem_unidade ? [" Primeiro cadastro: ", link(d.origem_unidade.href, d.origem_unidade.numero), "."] : []))
            : d.origem_unidade && h("p", { class: "observacao" },
              `Este contrato continuou de outra unidade gestora (${d.origem_unidade.orgao}, registro `,
              link(d.origem_unidade.href, d.origem_unidade.numero), ")."),
      d.aviso_cadastro_tardio && h("p", { class: "observacao" }, d.aviso_cadastro_tardio),
      d.origem_valor === "final" && !semOriginal && naSoma(d) !== null && h("p", { class: "observacao" },
        "Este registro foi encerrado e o contrato continuou em outro número. Contamos o valor final para não repetir o saldo."),
      !absorveLeitura && d.leitura && !d.conta_da_assinatura && h("p", { class: "observacao" }, d.leitura.tipo === "assinatura" ? `${publicadoComAlteracoes(d)} ` : `${d.leitura.texto.replaceAll("R$ ", "R$\u00a0")}. `,
        d.leitura.tipo === "assinatura_sem_final" && `O valor original publicado é ${exato(d.valor_original)}. `, h("small", {}, `${d.leitura.fonte}, em ${data(d.leitura.data)}.`)),
      somaVariosAnos({ ...d, valor_original: d.valor_na_assinatura, fim: d.fim_na_assinatura }) && h("p", { class: "observacao" },
        `O valor na assinatura é o da vigência de ${data(d.inicio)} a ${data(d.fim_na_assinatura)}. O contrato foi prorrogado até ${data(d.fim_atual)}, e o valor atualizado soma todo o período.`),
      h("dl", { class: "numeros" },
        ...(ata
          ? [numeroGrande("Limite da ata", d.limite_ata === null ? "Não informado" : reaisExatos(d.limite_ata), nota ?? "É o máximo que pode ser comprado, não um gasto. Não entra nas somas."),
            comExecucao(d) && numeroPago(d)]
          : [
            numeroGrande(rotuloValorPrincipal(d), exato(d.valor_na_assinatura), nota ?? (semOriginal ? EM_CONFERENCIA : prazo !== "" && `Vigência: ${prazo}.`)),
            numeroGrande("Valor atualizado", exato(d.valor_atual),
              nota ?? (semAtual ? EM_CONFERENCIA : d.diferenca_omitida_cadastros ? "Só do cadastro atual. Não inclui o que mudou nos cadastros anteriores." : undefined)),
            !d.diferenca_omitida_cadastros && d.diferenca !== null && numeroGrande("Diferença", d.diferenca === 0 ? "Nenhuma" : comSinal(d.diferenca),
              d.origem_valor === "assinatura" && "Do valor na assinatura até o atualizado. ",
              notaDaDiferenca(d)),
            comExecucao(d) && numeroPago(d),
            // Encerrado sem execução: o valor na assinatura não valeu, e dividi-lo por ano engana.
            d.fora_das_somas?.codigo !== "sem_execucao" && !d.prazo_acima_limite && d.equivalente_12_meses !== undefined && numeroGrande("Equivalente a 12 meses", reaisExatos(d.equivalente_12_meses),
              `Valor na assinatura dividido pelos meses do prazo, vezes 12. ${CONTA_DO_SITE} `, link("/metodologia#equivalente", "Como calculamos")),
            naSoma(d) !== null && numeroGrande("Valor que entrou na soma", reaisExatos(naSoma(d) ?? 0),
              NOTA_DA_SOMA[d.origem_valor]),
          ])),
      comoChegamos(d),
      d.nova_lei && h("p", { class: "observacao", style: "margin-top:20px" }, NOVA_LEI),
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

