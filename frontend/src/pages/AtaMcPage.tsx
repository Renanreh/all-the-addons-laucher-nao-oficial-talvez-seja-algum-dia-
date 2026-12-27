import React from "react";
import { useNavigate } from "react-router-dom";
import {
  DisableMod,
  EnableMod,
  GetMods,
  IsModEnabled,
  OpenModsExplorer,
} from "bindings/github.com/liteldev/LeviLauncher/internal/app/modsservice";
import { PageContainer } from "@/components/PageContainer";
import { useCurrentVersion } from "@/utils/CurrentVersionContext";
import { ROUTES } from "@/constants/routes";
import ataIcon from "@/assets/images/appicon.png";

type Mod = { name: string; version: string; author?: string; folder: string; enabled: boolean };

const button = "cursor-pointer rounded-full border border-border px-4 py-2 text-sm font-semibold disabled:cursor-not-allowed disabled:opacity-50";

/** Hub of the C++ (.dll) mods of the selected instance. */
export default function AtaMcPage() {
  const navigate = useNavigate();
  const { currentVersionName: instance } = useCurrentVersion();
  const [mods, setMods] = React.useState<Mod[]>([]);
  const [message, setMessage] = React.useState("");
  const [busy, setBusy] = React.useState(false);

  const reload = React.useCallback(async () => {
    if (!instance) return setMods([]);
    try {
      const list = ((await GetMods(instance)) as any[]) || [];
      setMods(
        await Promise.all(
          list.map(async (mod) => ({ ...mod, enabled: Boolean(await IsModEnabled(instance, mod.folder)) })),
        ),
      );
    } catch (error) {
      setMessage(String(error));
    }
  }, [instance]);

  React.useEffect(() => {
    setMessage("");
    void reload();
  }, [reload]);

  const toggle = async (mod: Mod) => {
    setBusy(true);
    try {
      const error = await (mod.enabled ? DisableMod : EnableMod)(instance, mod.folder);
      setMessage(error ? `Não foi possível alterar ${mod.name}: ${error}` : "");
      await reload();
    } catch (error) {
      setMessage(String(error));
    } finally {
      setBusy(false);
    }
  };

  return (
    <PageContainer>
      <div className="launcher-glass flex flex-wrap items-center gap-4 rounded-3xl border border-border/50 bg-surface/85 p-5">
        <img src={ataIcon} alt="All The Addons" className="h-14 w-14 rounded-xl" />
        <div className="min-w-0 flex-1">
          <h1 className="text-xl font-black">ATA MC</h1>
          <p className="text-sm text-muted">
            Mods C++ da instância: <strong>{instance || "nenhuma selecionada"}</strong>
          </p>
        </div>
        <button type="button" className={button} onClick={() => navigate(ROUTES.instances)}>Trocar instância</button>
        <button type="button" className={button} disabled={!instance} onClick={() => navigate(ROUTES.mods)}>Instalar mod</button>
        <button type="button" className={button} disabled={!instance} onClick={() => void OpenModsExplorer(instance)}>Abrir pasta</button>
      </div>

      {message && <p role="alert" className="text-sm text-danger">{message}</p>}

      {mods.length === 0 ? (
        <p className="launcher-glass rounded-3xl bg-surface/85 p-6 text-sm text-muted">
          Nenhum mod C++ instalado nesta instância.
        </p>
      ) : (
        mods.map((mod) => (
          <div key={mod.folder} className="launcher-glass flex items-center gap-4 rounded-2xl border border-border/50 bg-surface/85 p-4">
            <div className="min-w-0 flex-1">
              <p className="truncate font-bold">{mod.name}</p>
              <p className="truncate text-xs text-muted">
                {mod.version}{mod.author ? ` · ${mod.author}` : ""}
              </p>
            </div>
            <button type="button" className={button} disabled={busy} aria-pressed={mod.enabled} onClick={() => void toggle(mod)}>
              {mod.enabled ? "Ligado" : "Desligado"}
            </button>
          </div>
        ))
      )}
    </PageContainer>
  );
}
