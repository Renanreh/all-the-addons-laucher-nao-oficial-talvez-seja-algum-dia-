import React from "react";
import {
  ApplyPack,
  CheckPack,
  DeletePack,
  ListItems,
  ListPacks,
  SavePack,
} from "bindings/github.com/liteldev/LeviLauncher/internal/app/atdservice";

type Instance = { name: string; version: string };

const KINDS: Record<string, string> = {
  mod: "Mod",
  behavior: "Behavior Pack",
  resource: "Resource Pack",
};

const field = "w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-foreground";
const primary = "cursor-pointer rounded-full bg-brand-500 brand-primary-foreground px-4 py-2 text-sm font-semibold disabled:cursor-not-allowed disabled:opacity-50";
const secondary = "cursor-pointer rounded-full border border-border px-4 py-2 text-sm font-semibold";

export function AtdPacks({ instances }: { instances: Instance[] }) {
  const [open, setOpen] = React.useState(false);
  const [items, setItems] = React.useState<any[]>([]);
  const [packs, setPacks] = React.useState<any[]>([]);
  const [selected, setSelected] = React.useState<string[]>([]);
  const [name, setName] = React.useState("");
  const [version, setVersion] = React.useState("");
  const [problems, setProblems] = React.useState<any[]>([]);
  const [targets, setTargets] = React.useState<Record<string, string>>({});
  const [message, setMessage] = React.useState("");
  const [busy, setBusy] = React.useState(false);

  const versions = Array.from(new Set(instances.map((i) => i.version).filter(Boolean)));

  const reload = async () => {
    try {
      setItems(((await ListItems()) as any) || []);
      setPacks(((await ListPacks()) as any) || []);
    } catch (e) {
      setMessage(String(e));
    }
  };

  React.useEffect(() => {
    if (open) void reload();
  }, [open]);

  // Check again whenever the selection or the version changes.
  React.useEffect(() => {
    if (!open || selected.length === 0 || !version) {
      setProblems([]);
      return;
    }
    let active = true;
    void (async () => {
      const found = ((await CheckPack(selected, version)) as any) || [];
      if (active) setProblems(found);
    })();
    return () => {
      active = false;
    };
  }, [open, selected, version]);

  const run = async (action: () => Promise<any>, done: string) => {
    setBusy(true);
    setMessage("");
    try {
      const result: any = await action();
      if (result?.error) setMessage(result.error);
      else {
        setMessage([done, ...(result?.notes || [])].join(" "));
        await reload();
      }
    } catch (e) {
      setMessage(String(e));
    } finally {
      setBusy(false);
    }
  };

  const hasErrors = problems.some((p) => p.severity === "error");
  const canSave = !busy && !!name.trim() && !!version && selected.length > 0 && !hasErrors;

  return (
    <>
      <button type="button" className={primary} onClick={() => setOpen(true)}>
        Criar Pack
      </button>
      {open && (
        <div className="fixed inset-0 z-[100] flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal="true" aria-label="Criar Pack">
          <div className="flex max-h-[85vh] w-full max-w-2xl flex-col gap-3 overflow-y-auto rounded-2xl border border-border bg-background p-5">
            <div className="flex items-center justify-between">
              <h2 className="text-xl font-bold">Criar Pack</h2>
              <button type="button" className={secondary} onClick={() => setOpen(false)}>Fechar</button>
            </div>

            <label className="text-sm font-medium">
              Nome do pack
              <input className={field} value={name} onChange={(e) => setName(e.target.value)} />
            </label>
            <label className="text-sm font-medium">
              Versão do jogo
              <input className={field} list="atd-versions" value={version} onChange={(e) => setVersion(e.target.value.trim())} placeholder="ex.: 1.26.70" />
              <datalist id="atd-versions">{versions.map((v) => <option key={v} value={v} />)}</datalist>
            </label>

            <div className="max-h-56 shrink-0 overflow-y-auto rounded-lg border border-border p-2">
              {items.length === 0 && <p className="text-sm text-muted">Nenhum mod ou addon instalado.</p>}
              {items.map((it) => (
                <label key={it.id} className="flex cursor-pointer items-center gap-2 py-1 text-sm">
                  <input
                    type="checkbox"
                    checked={selected.includes(it.id)}
                    onChange={(e) => setSelected((s) => (e.target.checked ? [...s, it.id] : s.filter((x) => x !== it.id)))}
                  />
                  <span className="font-medium">{it.name}</span>
                  <span className="text-xs text-muted">
                    {KINDS[it.kind]} {it.version} {it.instance ? `· ${it.instance}` : ""}
                  </span>
                </label>
              ))}
            </div>

            {problems.length > 0 && (
              <ul className="space-y-2" role="alert">
                {problems.map((p, i) => (
                  <li key={i} className="rounded-lg border border-border p-2 text-sm">
                    <strong>{p.severity === "error" ? "❌" : "⚠️"} {p.item}</strong> {p.message}
                    <div className="text-muted">Como resolver: {p.fix}</div>
                  </li>
                ))}
              </ul>
            )}

            <button
              type="button"
              className={primary}
              disabled={!canSave}
              onClick={() => run(async () => {
                const result: any = await SavePack(name, version, selected);
                if (!result?.error) {
                  setName("");
                  setSelected([]);
                }
                return result;
              }, "Pack salvo.")}
            >
              Salvar
            </button>

            {message && <p className="text-sm font-medium" role="status">{message}</p>}

            {packs.length > 0 && <h3 className="mt-2 font-bold">Meus packs</h3>}
            {packs.map((p) => (
              <div key={p.id} className="flex flex-wrap items-center gap-2 rounded-lg border border-border p-2 text-sm">
                <span className="min-w-0 flex-1"><strong>{p.name}</strong> · {p.gameVersion} · {p.items?.length || 0} itens</span>
                <select
                  className="rounded-lg border border-border bg-surface px-2 py-1 text-sm text-foreground"
                  aria-label={`Instância para ${p.name}`}
                  value={targets[p.id] || ""}
                  onChange={(e) => setTargets((t) => ({ ...t, [p.id]: e.target.value }))}
                >
                  <option value="">Escolha a instância</option>
                  {instances.map((i) => <option key={i.name} value={i.name}>{i.name} ({i.version})</option>)}
                </select>
                <button type="button" className={secondary} disabled={busy || !targets[p.id]} onClick={() => run(() => ApplyPack(targets[p.id], p.id) as any, "Feito.")}>
                  Usar
                </button>
                <button type="button" className={secondary} disabled={busy} onClick={() => { if (window.confirm(`Excluir o pack "${p.name}"?`)) void run(() => DeletePack(p.id) as any, "Pack excluído."); }}>
                  Excluir
                </button>
              </div>
            ))}
          </div>
        </div>
      )}
    </>
  );
}
