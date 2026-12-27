export const NAV_LAYOUTS = [
  { id: "sidebar", label: "Lateral esquerda" },
  { id: "right", label: "Lateral direita" },
  { id: "navbar", label: "Barra no topo" },
  { id: "bottom", label: "Dock embaixo" },
  { id: "topLeft", label: "Flutuante em cima à esquerda" },
  { id: "bottomRight", label: "Flutuante embaixo à direita" },
  { id: "center", label: "Minimalista no centro" },
] as const;

export type NavLayout = (typeof NAV_LAYOUTS)[number]["id"];

/** Reads the saved layout; unknown values fall back to the left sidebar. */
export const readNavLayout = (): NavLayout => {
  try {
    const saved = localStorage.getItem("app.layoutMode");
    return NAV_LAYOUTS.find((l) => l.id === saved)?.id ?? "sidebar";
  } catch {
    return "sidebar";
  }
};
