import assert from "node:assert/strict";
import { test } from "node:test";
import { avisoSistemaFaltando, conferidos, perguntaDoCorte, periodoPorExtenso, aberturaFornecedores, aberturaOrgaos, apoio, manchete, origemDoRamo, parteDasObras, tituloAnual, tituloMapa, tituloOrgaos, somaVariosAnos, duracao, vigencia, prazoLongo, publicadoComAlteracoes, semPrazo } from "../src/frases.ts";
import type { Ano, Home, OrgaoHome, Periodo } from "../src/tipos.ts";

const semNbsp = (s: string): string => s.replaceAll("\u00a0", " ");
const periodo = (valor: number, valor_anterior: number): Periodo => ({ contratos: 4809, valor, contratos_anterior: 5492, valor_anterior });

const home = (total: Periodo, obras: Periodo = periodo(0, 0)): Home => ({
  corte: { ano: 2026, data: "2026-12-06", sigef: "2026-12-27", sicop: "2026-12-06", data_ano_anterior: "2025-12-06" },
  total, obras, mediana: 0, faixas: [{ chave: "a-partir-de-10-milhoes", contratos: 77, valor: total.valor * 0.57 }],
  grandes: [], destaques: [], anos: [], orgaos: [], valor_prazo_longo: 0,
});

test("a manchete vale para alta, queda, estabilidade e ano sem base", () => {
  for (const [agora, antes, quer] of [
    [4.9787e9, 3.5704e9, "O Estado contratou R$ 5 bilhões, 39% a mais que em 2025"],
    [3e9, 4e9, "O Estado contratou R$ 3 bilhões, 25% a menos que em 2025"],
    [4.05e9, 4e9, "O Estado contratou R$ 4,1 bilhões, quase o mesmo que em 2025"],
    [3.95e9, 4e9, "O Estado contratou R$ 4 bilhões, quase o mesmo que em 2025"],
    [4e9, 0, "O Estado contratou R$ 4 bilhões"],
  ] as const) assert.equal(semNbsp(manchete(home(periodo(agora, antes)))), quer);
});

test("o apoio diz a parte das obras só quando ela é maioria", () => {
  const t = periodo(4978.7e6, 3570.4e6);
  assert.equal(parteDasObras(t, periodo(1931.8e6, 1042.7e6)), "Quase dois terços do aumento vieram de obras.");
  assert.equal(parteDasObras(t, periodo(1100e6, 1042.7e6)), "");
  assert.equal(parteDasObras(periodo(2e9, 3e9), periodo(0.1e9, 1.05e9)), "Quase toda a queda veio de obras.");
  assert.equal(parteDasObras(t, periodo(3000e6, 1000e6)), "", "obras subiram mais que o total: a frase não vale");
  assert.equal(semNbsp(apoio(home(t, periodo(1931.8e6, 1042.7e6)))),
    "Foram 4.809 contratos. No mesmo período de 2025, foram 5.492, somando R$ 3,6 bilhões. Quase dois terços do aumento vieram de obras.");
});

test("título do mapa", () => {
  assert.equal(tituloMapa(home(periodo(100, 1))), "77 contratos concentram 57% do valor");
  assert.equal(tituloMapa({ ...home(periodo(100, 1)), faixas: [] }), "Os contratos de 2026, por tamanho");
});

test("título do gráfico anual", () => {
  const a = (ano: number, bens: number, obras: number, incompleto = false): Ano => ({ ano, bens_e_servicos: bens, obras, contratos: 1, incompleto });
  assert.equal(tituloAnual([a(2022, 40, 47), a(2026, 30, 19, true)]), "2022 ainda é o ano de maior valor; mais da metade veio de obras");
  assert.equal(tituloAnual([a(2022, 40, 10), a(2026, 60, 19, true)]), "2026 já é o ano de maior valor");
  assert.equal(tituloAnual([]), "Valor contratado por ano");
});

test("título dos órgãos", () => {
  const o = (frase: string, posicao_anterior: number): OrgaoHome => ({ nome: "", curto: "", frase, slug: "", contratos: 1, valor: 1, valor_anterior: 1, posicao_anterior });
  assert.equal(tituloOrgaos([o("a Educação", 1), o("a Secretaria de Justiça", 67)], 2026), "A Educação é quem mais contrata; a Secretaria de Justiça subiu para o 2º lugar");
  assert.equal(tituloOrgaos([o("a Educação", 1), o("o Fundo Estadual de Saúde", 2)], 2026), "A Educação é quem mais contrata");
  assert.equal(tituloOrgaos([o("o Fundo Estadual de Saúde", 2), o("a Educação", 1)], 2026), "O Fundo Estadual de Saúde passou a ser quem mais contrata");
  assert.equal(tituloOrgaos([o("", 1)], 2026), "Órgãos que mais contratam em 2026");
});

test("aberturas das listas", () => {
  assert.equal(aberturaOrgaos("Secretaria de Estado da Educação", "a Educação", 1, 2026), "A Educação foi quem mais contratou em 2026");
  assert.equal(aberturaOrgaos("", "", 0, 2026), "Órgãos do Governo do Estado");
  assert.equal(aberturaFornecedores(25, 100, 0), "As 10 maiores empresas somam 25% do valor contratado desde 2016");
});

test("o valor atualizado soma vários anos só quando as datas e o valor mostram", () => {
  const c = { tipo: "contrato" as const, inicio: "2020-11-23", fim: "2022-11-22", fim_atual: "2026-11-22", valor_original: 100, valor_atual: 370, diferenca: 270 };
  assert.equal(somaVariosAnos(c), true);
  assert.equal(somaVariosAnos({ ...c, tipo: "obra" }), false);
  assert.equal(somaVariosAnos({ ...c, fim_atual: "2022-12-22" }), false);
  assert.equal(somaVariosAnos({ ...c, fim: "" }), false);
  assert.equal(somaVariosAnos({ ...c, valor_atual: 105, diferenca: 5 }), false);
  assert.equal(somaVariosAnos({ ...c, diferenca: null }), false);
  assert.equal(somaVariosAnos({ ...c, leitura: { tipo: "alteracao_unica", texto: "", fonte: "", data: "" } }), false);
  assert.equal(somaVariosAnos({ ...c, leitura: { tipo: "original_alterado", texto: "", fonte: "", data: "" } }), false);
});

test("a vigência sai em palavras, contando o primeiro e o último dia", () => {
  for (const [de, ate, quer] of [
    ["2026-02-01", "2031-01-31", "5 anos"], ["2021-01-01", "2021-12-31", "1 ano"], ["2026-05-06", "2027-05-06", "1 ano"],
    ["2025-01-01", "2026-01-31", "1 ano e 1 mês"], ["2025-01-31", "2025-02-28", "1 mês"], ["2026-03-10", "2026-03-10", "1 dia"],
    ["2026-01-01", "2028-06-15", "2 anos, 5 meses e 15 dias"], ["2024-02-29", "2025-02-28", "1 ano"], ["2026-01-02", "2025-01-01", ""],
  ] as const) assert.equal(duracao(de, ate), quer, `${de} a ${ate}`);
  assert.equal(vigencia({ inicio: "2026-02-01", fim_na_assinatura: "2031-01-31" }), "5 anos, de 01/02/2026 a 31/01/2031");
  assert.equal(vigencia({ inicio: "2026-02-01", fim_na_assinatura: "" }), "");
});

test("a parte dos contratos longos e o prazo não confirmado", () => {
  assert.equal(semNbsp(prazoLongo({ valor_prazo_longo: 1.4e9 })),
    "Desse valor, R$ 1,4 bilhão vem de contratos de bens e serviços assinados por mais de um ano, com pagamento previsto ao longo da vigência.");
  assert.equal(semNbsp(prazoLongo({ valor_prazo_longo: 1.94e9 })),
    "Desse valor, R$ 1,9 bilhão vem de contratos de bens e serviços assinados por mais de um ano, com pagamento previsto ao longo da vigência.");
  assert.equal(semNbsp(prazoLongo({ valor_prazo_longo: 2.1e9 })),
    "Desse valor, R$ 2,1 bilhões vêm de contratos de bens e serviços assinados por mais de um ano, com pagamento previsto ao longo da vigência.");
  assert.equal(semNbsp(prazoLongo({ valor_prazo_longo: 1.5e6 })),
    "Desse valor, R$ 1,5 milhão vem de contratos de bens e serviços assinados por mais de um ano, com pagamento previsto ao longo da vigência.");
  assert.equal(semNbsp(prazoLongo({ valor_prazo_longo: 2.5e6 })),
    "Desse valor, R$ 2,5 milhões vêm de contratos de bens e serviços assinados por mais de um ano, com pagamento previsto ao longo da vigência.");
  assert.equal(prazoLongo({ valor_prazo_longo: 0 }), "");
  assert.equal(semPrazo({ prazo_nao_confirmado: 1 }), "1 contrato está com prazo não confirmado e entra com o valor inteiro.");
  assert.equal(semPrazo({ prazo_nao_confirmado: 2 }), "2 contratos estão com prazo não confirmado e entram com o valor inteiro.");
  assert.equal(semPrazo({ prazo_nao_confirmado: 0 }), "");
});

test("o original publicado só é citado quando já inclui alterações", () => {
  const leitura = (tipo: "assinatura" | "assinatura_sem_final" | "original_alterado") => ({ tipo, texto: "", fonte: "", data: "" });
  const quer = "O Portal da Transparência publica R$ 45.580.756,01 como valor original, mas esse número já inclui alterações feitas depois da assinatura.";
  assert.equal(semNbsp(publicadoComAlteracoes({ valor_original: 45580756.01, leitura: leitura("assinatura") })), quer);
  assert.equal(publicadoComAlteracoes({ valor_original: 1, leitura: leitura("assinatura_sem_final") }), "");
  assert.equal(publicadoComAlteracoes({ valor_original: 1, leitura: leitura("original_alterado") }), "");
  assert.equal(publicadoComAlteracoes({ valor_original: 1 }), "");
});

test("a pergunta do corte só aparece com datas diferentes", () => {
  assert.equal(perguntaDoCorte({ data: "2026-12-06", sigef: "2026-12-27", sicop: "2026-12-06" }), "Por que duas datas?");
  assert.equal(perguntaDoCorte({ data: "2026-12-27", sigef: "2026-12-27", sicop: "2026-12-27" }), "");
  assert.equal(perguntaDoCorte({ data: "2026-12-27", sigef: "2026-12-27", sicop: "" }), "");
});

test("a data da conferência é a mais recente", () => {
  assert.equal(conferidos(["2026-12-27", "2026-12-28", "2026-12-27"]), "Conferidos na fonte indicada, o último em 28/12/2026.");
  assert.equal(conferidos(["2026-12-27", "2026-12-27"]), "Conferidos na fonte indicada em 27/12/2026.");
});

test("a ficha diz de onde veio o ramo", () => {
  const classificacao = { codigo: "161", nome: "Prestação de Serviços Terceirizados" };
  assert.equal(origemDoRamo({ ramo_origem: "oficial", classificacao }), "Classificação do Estado: Prestação de Serviços Terceirizados");
  assert.equal(origemDoRamo({ ramo_origem: "oficial_e_texto", classificacao }),
    "Classificação do Estado: Prestação de Serviços Terceirizados. O texto do contrato também foi usado para definir o ramo");
  assert.equal(origemDoRamo({ ramo_origem: "texto" }), "Classificação automática pelo texto do contrato");
  assert.equal(origemDoRamo({ ramo_origem: "obra" }), "Registro do sistema de obras do Estado");
});

test("virada de ano (cenários A, B, 31/03 e 01/04): aviso de sistema faltando e período", () => {
  assert.equal(avisoSistemaFaltando({ ano: 2027, sigef: "2027-01-31", sicop: "2027-01-31" }), "");
  assert.equal(periodoPorExtenso({ ano: 2027, data: "2027-01-31", sigef: "2027-01-31", sicop: "2027-01-31" }), "1º de janeiro a 31 de janeiro de 2027");
  assert.equal(avisoSistemaFaltando({ ano: 2026, sigef: "2027-01-31", sicop: "2026-12-06" }), "");
  assert.match(avisoSistemaFaltando({ ano: 2026, sigef: "2027-01-31", sicop: "2026-12-06" }, 2027), /Obras \(SICOP\) ainda não têm dados de 2027/);
  assert.equal(avisoSistemaFaltando({ ano: 2026, sigef: "2027-03-31", sicop: "2026-12-06" }), "");
  assert.match(avisoSistemaFaltando({ ano: 2027, sigef: "2027-04-01", sicop: "2026-12-06", sistema_sem_ano: "obras" }), /Obras \(SICOP\) ainda não têm dados de 2027/);
  assert.match(avisoSistemaFaltando({ ano: 2027, sigef: "2027-04-01", sicop: "2026-12-06", sistema_sem_ano: "obras" }, 2027), /Obras \(SICOP\) ainda não têm dados de 2027/);
  assert.equal(avisoSistemaFaltando({ ano: 2027, sigef: "2027-04-01", sicop: "2026-12-06", sistema_sem_ano: "obras" }, 2026), "");
  assert.equal(avisoSistemaFaltando({ ano: 2027, sigef: "2027-04-01", sicop: "2026-12-06", sistema_sem_ano: "obras" }, 2025), "");
  assert.match(avisoSistemaFaltando({ ano: 2027, sigef: "2026-12-27", sicop: "2027-04-01", sistema_sem_ano: "bens_e_servicos" }), /Bens e serviços \(SIGEF\) ainda não têm dados de 2027/);
  assert.match(avisoSistemaFaltando({ ano: 2027, sigef: "2026-12-27", sicop: "2027-04-01", sistema_sem_ano: "bens_e_servicos" }, 2027), /Bens e serviços \(SIGEF\) ainda não têm dados de 2027/);
  assert.equal(avisoSistemaFaltando({ ano: 2027, sigef: "2026-12-27", sicop: "2027-04-01", sistema_sem_ano: "bens_e_servicos" }, 2026), "");
  assert.equal(avisoSistemaFaltando({ ano: 2027, sigef: "2026-12-27", sicop: "2027-04-01", sistema_sem_ano: "bens_e_servicos" }, 2025), "");
});
