import { Browser } from "@wailsio/runtime";

const UPSTREAM = "https://github.com/LiteLDev/LeviLauncher";

/** Attribution for the upstream project. Keep it visible (GPL-3.0 notices). */
export function CreditsFooter() {
  return (
    <footer className="wails-no-drag fixed bottom-0 right-0 z-[50] flex h-5 items-center gap-2 rounded-tl-lg border-l border-t border-amber-500/60 bg-surface/90 px-3 text-[10px] leading-none text-muted">
      <span>
        All the Addons · Glauss Studios · Built using the Levidev codebase (LeviLauncher) · © 2024-2026 LeviMC /
        LiteLDev · Modified 2026 by Glauss Studios · GPL-3.0-only · No warranty
      </span>
      <button
        type="button"
        className="cursor-pointer font-semibold underline"
        onClick={() => Browser.OpenURL(UPSTREAM)}
      >
        Source of the original
      </button>
    </footer>
  );
}
