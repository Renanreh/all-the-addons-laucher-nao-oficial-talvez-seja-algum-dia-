import { useCallback, useEffect, useState } from "react";
import {
  CheckNow,
  SetAutoUpdate,
  SetPerformance,
  Status,
} from "bindings/github.com/liteldev/LeviLauncher/internal/app/ataservice";

/** Home panel: performance mode and CurseForge addon updates. */
export function AtaPanel() {
  const [status, setStatus] = useState<any>(null);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const refresh = useCallback(async () => {
    try {
      setStatus(await Status());
    } catch (e) {
      console.warn("Failed to read the status", e);
    }
  }, []);
  useEffect(() => {
    void refresh();
  }, [refresh]);
  if (!status) return null;

  const run = async (action: () => Promise<string>) => {
    setBusy(true);
    try {
      setMessage(await action());
    } catch (e: any) {
      setMessage(String(e?.message || e));
    }
    await refresh();
    setBusy(false);
  };

  return (
    <div className="atd-menu" aria-label="Desempenho e atualizações">
      <label className="flex items-center gap-2 font-bold">
        <input
          type="checkbox"
          checked={status.performance}
          disabled={busy}
          onChange={(e) => {
            const on = e.target.checked;
            void run(() => SetPerformance(on));
          }}
        />
        Modo Desempenho
      </label>
      <span className="text-xs">Gráficos mais leves para aguentar mais addons.</span>
      <label className="flex items-center gap-2 font-bold">
        <input
          type="checkbox"
          checked={status.autoUpdate}
          disabled={busy || !status.hasKey}
          onChange={(e) => {
            const on = e.target.checked;
            void run(() => SetAutoUpdate(on));
          }}
        />
        Atualizar addons a cada 5 dias
      </label>
      {status.hasKey ? (
        <>
          <span className="text-xs">
            Addons acompanhados: {status.tracked}. Última busca: {status.lastCheck || "nunca"}.
          </span>
          <button
            type="button"
            disabled={busy}
            onClick={() => void run(async () => ((await CheckNow()) || []).join("\n"))}
          >
            {busy ? "Procurando..." : "Atualizar agora"}
          </button>
        </>
      ) : (
        <span className="text-xs">Ainda falta a chave do CurseForge da Glauss Studios.</span>
      )}
      {(message || status.log?.length > 0) && (
        <span className="text-xs whitespace-pre-line">{message || status.log.join("\n")}</span>
      )}
    </div>
  );
}
