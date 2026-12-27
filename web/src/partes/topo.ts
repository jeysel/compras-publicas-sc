const CHAVE = "contratos-tema";
type Tema = "claro" | "escuro";

export function iniciarTopo(): void {
  const menu = document.getElementById("menu");
  const abrir = document.getElementById("botao-menu");
  if (menu && abrir) {
    const mudar = (aberto: boolean): void => {
      menu.classList.toggle("aberto", aberto);
      abrir.setAttribute("aria-expanded", String(aberto));
      abrir.setAttribute("aria-label", aberto ? "Fechar menu" : "Abrir menu");
    };
    abrir.addEventListener("click", () => mudar(!menu.classList.contains("aberto")));
    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape" && menu.classList.contains("aberto")) {
        mudar(false);
        abrir.focus();
      }
    });
  }

  const botao = document.getElementById("botao-tema");
  if (!botao) return;
  const sistema = window.matchMedia("(prefers-color-scheme: dark)");
  const salvo = (): string | null => {
    try {
      return localStorage.getItem(CHAVE);
    } catch {
      return null; // navegador sem armazenamento: vale o tema do sistema
    }
  };
  const aplicar = (tema: Tema): void => {
    document.documentElement.dataset.tema = tema;
    botao.textContent = tema === "escuro" ? "Claro" : "Escuro";
    botao.setAttribute("aria-label", tema === "escuro" ? "Mudar para o tema claro" : "Mudar para o tema escuro");
  };
  aplicar(document.documentElement.dataset.tema === "escuro" ? "escuro" : "claro");
  botao.addEventListener("click", () => {
    const novo: Tema = document.documentElement.dataset.tema === "escuro" ? "claro" : "escuro";
    aplicar(novo);
    try {
      localStorage.setItem(CHAVE, novo);
    } catch {
      // sem armazenamento, a escolha vale só nesta página
    }
  });
  sistema.addEventListener("change", (e) => {
    if (salvo() === null) aplicar(e.matches ? "escuro" : "claro");
  });
}
