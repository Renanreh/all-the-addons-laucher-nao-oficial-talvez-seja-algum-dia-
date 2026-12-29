import React, { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Browser } from "@wailsio/runtime";
import { HasCurseForgeKey } from "bindings/github.com/liteldev/LeviLauncher/internal/app/ataservice";
import { ROUTES } from "@/constants/routes";

const SITE = "https://www.curseforge.com/minecraft-bedrock";

/** The built-in catalogue needs a Glauss Studios key; without one, use the website. */
export function CurseForgeGate({ children }: { children: React.ReactNode }) {
  const navigate = useNavigate();
  const [hasKey, setHasKey] = useState<boolean | null>(null);
  useEffect(() => {
    void HasCurseForgeKey()
      .then((v) => setHasKey(Boolean(v)))
      .catch(() => setHasKey(false));
  }, []);
  if (hasKey === null) return null;
  if (hasKey) return <>{children}</>;
  return (
    <div className="p-6 flex flex-col items-start gap-3 max-w-xl">
      <h1 className="text-2xl font-bold">CurseForge</h1>
      <p>
        1. Clique em "Abrir o CurseForge". O site abre no seu navegador.
        <br />
        2. Escolha um addon e baixe o arquivo (.mcaddon ou .mcpack).
        <br />
        3. Volte aqui, clique em "Conteúdo instalado" e arraste o arquivo para dentro da janela.
      </p>
      <p className="text-sm text-muted">
        A lista do CurseForge dentro do launcher será ligada quando a Glauss Studios tiver a
        própria chave do CurseForge.
      </p>
      <div className="flex gap-2 flex-wrap">
        <button type="button" className="rounded-lg border border-border px-4 py-2 font-bold cursor-pointer" onClick={() => void Browser.OpenURL(SITE)}>
          Abrir o CurseForge
        </button>
        <button type="button" className="rounded-lg border border-border px-4 py-2 cursor-pointer" onClick={() => navigate(ROUTES.contentPackages)}>
          Conteúdo instalado
        </button>
      </div>
    </div>
  );
}
