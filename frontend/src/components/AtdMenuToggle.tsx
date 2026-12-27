import React from "react";
import {
  GetMenuEnabled,
  SetMenuEnabled,
} from "bindings/github.com/liteldev/LeviLauncher/internal/app/atdservice";

export function AtdMenuToggle() {
  const [enabled, setEnabled] = React.useState(false);
  const [busy, setBusy] = React.useState(true);
  const [error, setError] = React.useState("");

  React.useEffect(() => {
    void (async () => {
      try {
        setEnabled(Boolean(await GetMenuEnabled()));
      } finally {
        setBusy(false);
      }
    })();
  }, []);

  const change = async (next: boolean) => {
    setBusy(true);
    setError("");
    try {
      const result: any = await SetMenuEnabled(next);
      if (result?.error) setError(result.error);
      setEnabled(Boolean(await GetMenuEnabled()));
    } catch (e) {
      setError(String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <label className="flex cursor-pointer items-center justify-between gap-4 rounded-xl border border-border p-4">
      <span>
        <span className="block font-medium">Menu do Minecraft com nuvens</span>
        <span className="block text-xs text-muted">Céu com nuvens e "All the Addons" na tela inicial do jogo. Vale na próxima vez que o jogo abrir.</span>
        {error && <span className="block text-xs text-danger">{error}</span>}
      </span>
      <input type="checkbox" className="h-5 w-5" checked={enabled} disabled={busy} onChange={(e) => void change(e.target.checked)} />
    </label>
  );
}
