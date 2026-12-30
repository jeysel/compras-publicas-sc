import assert from "node:assert/strict";
import { test } from "node:test";
import { valorPlural } from "../src/formato.ts";
import { normalizarAba } from "../src/paginas/contratos.ts";
import { filtrarOrgaos } from "../src/paginas/listas.ts";
import { DEPOIS_DO_CORTE_CURTO, temDepoisDoCorte, textoDepoisDoCorte } from "../src/partes/contratos.ts";
import { cortarObjeto, dadosTopoContrato, LIMITE_OBJETO } from "../src/partes/topo-contrato.ts";
import type { Contrato, Ficha, ListaOrgaos } from "../src/tipos.ts";

const TEXTO_OMITIDO = "Atendimento de saúde ou assistência a uma pessoa. O texto foi omitido para proteger a identidade dela.";

type EntradaTopo = Pick<
  Ficha,
  "tipo" | "fornecedor" | "raiz_cnpj" | "pessoa_fisica" | "orgao" | "orgao_slug" | "objeto" | "objeto_completo" | "texto_omitido"
>;

const baseFicha = (muda: Partial<EntradaTopo> = {}): EntradaTopo => ({
  tipo: "contrato",
  fornecedor: "Empresa Exemplo Ltda",
  raiz_cnpj: "12345678",
  pessoa_fisica: false,
  orgao: "Secretaria de Estado da Saúde",
  orgao_slug: "ses",
  objeto: "Aquisição de medicamentos.",
  objeto_completo: "Aquisição de medicamentos.",
  texto_omitido: false,
  ...muda,
});

test("objeto curto, longo, vazio e omitido no topo do contrato", () => {
  const curto = cortarObjeto("Aquisição de medicamentos.");
  assert.deepEqual(curto, { resumo: "Aquisição de medicamentos.", completo: "Aquisição de medicamentos.", cortado: false });

  const vazio = cortarObjeto("   ");
  assert.deepEqual(vazio, { resumo: "", completo: "", cortado: false });

  const omitido = cortarObjeto(TEXTO_OMITIDO);
  assert.deepEqual(omitido, { resumo: TEXTO_OMITIDO, completo: TEXTO_OMITIDO, cortado: false });

  const longoTexto = "Contratação de empresa especializada para prestação de serviços contínuos de manutenção preventiva e corretiva de equipamentos hospitalares em diversas unidades do Estado de Santa Catarina.";
  assert.ok(longoTexto.length > LIMITE_OBJETO);
  const longo = cortarObjeto(longoTexto);
  assert.equal(longo.cortado, true);
  assert.equal(longo.completo, longoTexto);
  assert.ok(longo.resumo.endsWith("…"));
  assert.ok(longo.resumo.length <= LIMITE_OBJETO + 1);
  // Cortado no fim de uma palavra: o prefixo sem "…" é seguido de espaço ou fim no texto original.
  const semReticencias = longo.resumo.slice(0, -1);
  assert.ok(longoTexto.startsWith(semReticencias));
  const proximo = longoTexto[semReticencias.length];
  assert.ok(proximo === " " || proximo === "," || proximo === "." || proximo === ";" || proximo === ":");
});

test("topo do contrato: empresa com link, pessoa física protegida sem link e os quatro tipos", () => {
  for (const tipo of ["contrato", "autorizacao", "obra", "ata"] as const) {
    const d = dadosTopoContrato(baseFicha({ tipo }));
    assert.equal(d.fornecedor, "Empresa Exemplo Ltda");
    assert.equal(d.fornecedorHref, "/fornecedores/12345678");
    assert.equal(d.orgao, "Secretaria de Estado da Saúde");
    assert.equal(d.orgaoHref, "/orgaos/ses");
    assert.equal(d.objeto.completo, "Aquisição de medicamentos.");
  }

  const pf = dadosTopoContrato(baseFicha({
    fornecedor: "Nome que não deve aparecer",
    raiz_cnpj: "99999999",
    pessoa_fisica: true,
    objeto: TEXTO_OMITIDO,
    objeto_completo: TEXTO_OMITIDO,
    texto_omitido: true,
  }));
  assert.equal(pf.fornecedor, "Pessoa física");
  assert.equal(pf.fornecedorHref, undefined);
  assert.equal(pf.objeto.resumo, TEXTO_OMITIDO);
  assert.equal(pf.objeto.cortado, false);
});

test("endereços antigos das abas continuam funcionando sob Mudanças de valor", () => {
  assert.deepEqual(normalizarAba("aumentos"), { aba: "aumentos", abaVisivel: "mudancas" });
  assert.deepEqual(normalizarAba("reducoes"), { aba: "reducoes", abaVisivel: "mudancas" });
  assert.deepEqual(normalizarAba("mudancas"), { aba: "aumentos", abaVisivel: "mudancas" });
  assert.deepEqual(normalizarAba("todos"), { aba: "todos", abaVisivel: "todos" });
  assert.deepEqual(normalizarAba("fora-da-soma"), { aba: "fora-da-soma", abaVisivel: "fora-da-soma" });
  assert.deepEqual(normalizarAba("invalida"), { aba: "todos", abaVisivel: "todos" });
  assert.deepEqual(normalizarAba(undefined), { aba: "todos", abaVisivel: "todos" });
});

test("lista com e sem contrato depois do corte", () => {
  const comCorte: Pick<Contrato, "fora_das_somas">[] = [
    { fora_das_somas: undefined },
    { fora_das_somas: { codigo: "depois_do_corte", texto: "Entra na soma quando os dados do seu sistema chegarem a essa data" } },
  ];
  const semCorte: Pick<Contrato, "fora_das_somas">[] = [
    { fora_das_somas: undefined },
    { fora_das_somas: { codigo: "em_edicao", texto: "Registro ainda em edição na fonte" } },
  ];
  assert.equal(temDepoisDoCorte(comCorte), true);
  assert.equal(temDepoisDoCorte(semCorte), false);
  assert.equal(temDepoisDoCorte([]), false);
  assert.equal(DEPOIS_DO_CORTE_CURTO, "ainda fora da soma");
  assert.equal(
    textoDepoisDoCorte({ data: "2026-12-06", sigef: "2026-12-27", sicop: "2026-12-06" }),
    "Contratos assinados depois da data dos dados do seu sistema ainda não entram na soma. Os dados vão até 27/12/2026 em bens e serviços e até 06/12/2026 em obras.",
  );
  assert.equal(
    textoDepoisDoCorte({ data: "2026-12-27", sigef: "2026-12-27", sicop: "2026-12-27" }),
    "Contratos assinados depois da data dos dados do seu sistema ainda não entram na soma. Os dados vão até 27/12/2026.",
  );
});

test("verbo no singular e no plural para valor por extenso", () => {
  assert.equal(valorPlural(1.4e9), false);
  assert.equal(valorPlural(1.94e9), false);
  assert.equal(valorPlural(1.96e9), true);
  assert.equal(valorPlural(2e9), true);
  assert.equal(valorPlural(2.1e9), true);
  assert.equal(valorPlural(1.5e6), false);
  assert.equal(valorPlural(2e6), true);
  assert.equal(valorPlural(50_000), true);
  assert.equal(valorPlural(1.5), false);
  assert.equal(valorPlural(2), true);
});

test("lista de órgãos esconde zerados no ano escolhido e mantém todos na busca", () => {
  type Orgao = ListaOrgaos["itens"][number];
  const mk = (slug: string, contratos: number, ativo = true): Orgao => ({
    nome: slug, sigla: slug, slug, frase: "", ativo, ultimo_contrato: "2026-11-01",
    contratos, valor: contratos * 100, mediana: contratos > 0 ? 100 : null, maior_valor: contratos > 0 ? 100 : null, maior_numero: "", maior_href: "",
  });
  const itens = [mk("a", 5), mk("b", 0), mk("c", 0)];

  const anoFechado = filtrarOrgaos(itens, 2026, 4, false, false);
  assert.equal(anoFechado.visiveis.length, 1);
  assert.equal(anoFechado.escondidos, 6);
  assert.equal(anoFechado.mostrarBotao, true);
  assert.equal(anoFechado.textoBotao, "Mostrar órgãos sem contratos em 2026 (6)");

  const anoAberto = filtrarOrgaos(itens, 2026, 4, true, false);
  assert.equal(anoAberto.visiveis.length, 3);
  assert.equal(anoAberto.mostrarBotao, true);
  assert.equal(anoAberto.textoBotao, "Esconder órgãos sem contratos em 2026");

  const busca = filtrarOrgaos(itens, 2026, 0, false, true);
  assert.equal(busca.visiveis.length, 3);
  assert.equal(busca.mostrarBotao, false);

  const todosAnos = filtrarOrgaos(itens, 0, 4, false, false);
  assert.equal(todosAnos.visiveis.length, 3);
  assert.equal(todosAnos.textoBotao, "Mostrar órgãos sem contratos recentes (4)");
});
