// Cálculo do mapa do dinheiro: um bloco por contrato grande e três faixas.
// Função pura: as áreas somam 100% e nenhum bloco sai da borda (tests/).

export interface Retangulo {
  x: number;
  y: number;
  largura: number;
  altura: number;
}

export interface Mapa {
  blocos: Retangulo[];
  faixas: Retangulo[];
}

const soma = (v: readonly number[]): number => v.reduce((a, b) => a + b, 0);

/** Pior proporção entre os lados, se estes valores dividirem a mesma tira. */
function pior(tira: readonly number[], lado: number): number {
  const s = soma(tira);
  let p = 0;
  for (const v of tira) p = Math.max(p, (lado * lado * v) / (s * s), (s * s) / (lado * lado * v));
  return p;
}

/** Treemap em tiras: preenche o lado menor e só abre tira nova quando piora. */
export function quadricular(areas: readonly number[], r: Retangulo): Retangulo[] {
  const saida: Retangulo[] = [];
  let { x, y, largura, altura } = r;
  let i = 0;
  while (i < areas.length) {
    const lado = Math.min(largura, altura);
    let tira: number[] = [areas[i]!];
    let j = i + 1;
    while (j < areas.length) {
      const proxima = [...tira, areas[j]!];
      if (pior(proxima, lado) > pior(tira, lado)) break;
      tira = proxima;
      j++;
    }
    const total = soma(tira);
    const deitada = largura < altura;
    // A última tira fecha o retângulo: assim o arredondamento não vaza a borda.
    const espessura = j === areas.length ? (deitada ? altura : largura) : total / lado;
    let ao = 0;
    tira.forEach((v, k) => {
      const comprimento = k === tira.length - 1 ? lado - ao : (v / total) * lado;
      saida.push(
        deitada
          ? { x: x + ao, y, largura: comprimento, altura: espessura }
          : { x, y: y + ao, largura: espessura, altura: comprimento },
      );
      ao += comprimento;
    });
    if (deitada) {
      y += espessura;
      altura -= espessura;
    } else {
      x += espessura;
      largura -= espessura;
    }
    i = j;
  }
  return saida;
}

/**
 * Divide a área entre os blocos e as faixas. Em pé (celular), as faixas ficam
 * embaixo; deitado, à direita. As medidas saem em porcentagem da área.
 */
export function montarMapa(grandes: readonly number[], faixas: readonly number[], largura: number, altura: number, emPe: boolean): Mapa {
  const g = grandes.map((v) => Math.max(v, 0));
  const f = faixas.map((v) => Math.max(v, 0));
  const total = soma(g) + soma(f);
  if (total <= 0 || largura <= 0 || altura <= 0) return { blocos: [], faixas: [] };
  const parte = soma(g) / total;
  const area = largura * altura;

  const campo: Retangulo = emPe
    ? { x: 0, y: 0, largura, altura: altura * parte }
    : { x: 0, y: 0, largura: largura * parte, altura };
  const visiveis = g.filter((v) => v > 0);
  const calculados = parte > 0 ? quadricular(visiveis.map((v) => (v / total) * area), campo) : [];
  let k = 0;
  const vazio: Retangulo = { x: 0, y: 0, largura: 0, altura: 0 };
  const blocos = g.map((v) => (v > 0 ? calculados[k++]! : vazio));

  const somaFaixas = soma(f);
  let ao = emPe ? altura * parte : 0;
  const fim = altura;
  const tiras = f.map((v, i) => {
    const disponivel = emPe ? altura * (1 - parte) : altura;
    const h = somaFaixas === 0 ? 0 : i === f.length - 1 ? fim - ao : (v / somaFaixas) * disponivel;
    const r: Retangulo = emPe
      ? { x: 0, y: ao, largura, altura: h }
      : { x: largura * parte, y: ao, largura: largura * (1 - parte), altura: h };
    ao += h;
    return r;
  });

  const pct = (r: Retangulo): Retangulo => ({
    x: (r.x / largura) * 100,
    y: (r.y / altura) * 100,
    largura: (r.largura / largura) * 100,
    altura: (r.altura / altura) * 100,
  });
  return { blocos: blocos.map(pct), faixas: tiras.map(pct) };
}

/**
 * Largura exata de um texto cortado com reticências. O navegador corta em letras inteiras e deixa a
 * sobra depois das reticências. `larguras[k]` é a largura das primeiras k + 1 letras.
 */
export function larguraCortada(texto: string, larguras: readonly number[], reticencias: number, cabe: number): number {
  let largura = 0;
  for (let k = 0; k < larguras.length && larguras[k]! + reticencias <= cabe; k++) {
    if (texto[k] !== " ") largura = larguras[k]!;
  }
  return largura + reticencias;
}
