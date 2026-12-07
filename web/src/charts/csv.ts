/**
 * Exporta dados tabulares para CSV UTF-8 com BOM (compatível com Excel pt-BR,
 * separador ';'), neutralizando prefixos de fórmula (CWE-1236).
 */
const FORMULA_PREFIX_RE = /^[=+\-@\t\r]/;
const NUMERIC_STRING_RE = /^[+-]?\d+([.,]\d+)?$/;

function escaparCampoCSV(valor: string | number | null | undefined): string {
  if (valor == null) return "";
  let texto = String(valor);
  // Evita CSV Formula Injection em planilhas (Excel/LibreOffice) preservando números puros.
  if (typeof valor !== "number" && FORMULA_PREFIX_RE.test(texto) && !NUMERIC_STRING_RE.test(texto.trim())) {
    texto = `'${texto}`;
  }
  if (texto.includes(";") || texto.includes('"') || texto.includes("\n") || texto.includes("\r")) {
    return `"${texto.replaceAll('"', '""')}"`;
  }
  return texto;
}

export function exportarCSV(
  nomeArquivo: string,
  cabecalhos: string[],
  linhas: Array<Array<string | number | null | undefined>>,
): void {
  const conteudo = [
    cabecalhos.map(escaparCampoCSV).join(";"),
    ...linhas.map((linha) => linha.map(escaparCampoCSV).join(";")),
  ].join("\n");

  const blob = new Blob(["\uFEFF" + conteudo], { type: "text/csv;charset=utf-8;" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = nomeArquivo;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}
