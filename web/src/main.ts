import "@fontsource-variable/archivo/wdth.css";
import "./style.css";
import { iniciarTopo } from "./partes/topo.ts";

// Cada página baixa só o próprio código.
const paginas: Record<string, () => Promise<unknown>> = {
  inicio: () => import("./paginas/inicio.ts").then((m) => m.iniciar()),
  orgaos: () => import("./paginas/listas.ts").then((m) => m.orgaos()),
  fornecedores: () => import("./paginas/listas.ts").then((m) => m.fornecedores()),
  ramos: () => import("./paginas/ramos.ts").then((m) => m.listaRamos()),
  orgao: () => import("./paginas/detalhes.ts").then((m) => m.orgao()),
  fornecedor: () => import("./paginas/detalhes.ts").then((m) => m.fornecedor()),
  ramo: () => import("./paginas/ramos.ts").then((m) => m.detalheRamo()),
  contrato: () => import("./paginas/detalhes.ts").then((m) => m.contrato()),
  contratos: () => import("./paginas/contratos.ts").then((m) => m.iniciar()),
  ano: () => import("./paginas/ano.ts").then((m) => m.iniciar()),
  metodologia: () => import("./paginas/metodologia.ts").then((m) => m.iniciar()),
};

iniciarTopo();
void paginas[document.body.dataset.pagina ?? ""]?.();
