import { useLocation } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { FaCog, FaDownload, FaInfoCircle, FaList, FaRocket } from "react-icons/fa";
import ataIcon from "@/assets/images/appicon.png";
import { ROUTES, isRouteActive } from "@/constants/routes";
import { LAYOUT } from "@/constants/layout";
import type { NavLayout } from "@/constants/navLayouts";
import { ThemeSwitcher } from "@/components/ThemeSwitcher";

const PLACES: Partial<Record<NavLayout, string>> = {
  right: "right-0 top-14 bottom-5 w-14 flex-col items-center overflow-y-auto py-4",
  bottom: "bottom-6 left-1/2 -translate-x-1/2 rounded-2xl border border-border/50 px-3 py-2",
  topLeft: "left-3 top-16 rounded-2xl border border-border/50 p-1.5",
  bottomRight: "right-3 bottom-8 rounded-2xl border border-border/50 p-1.5",
  center: "left-1/2 top-16 -translate-x-1/2 rounded-full border border-border/30 px-2 py-1 opacity-90",
};

/** Navigation for the layouts other than the left sidebar and the top bar. */
export function AltNav({
  layout,
  navLocked,
  themeMode,
  tryNavigate,
}: {
  layout: NavLayout;
  navLocked: boolean;
  themeMode: string;
  tryNavigate: (path: string | number) => void;
}) {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const items = [
    { path: ROUTES.home, label: t("launcherpage.launch_button"), icon: <FaRocket size={18} /> },
    { path: ROUTES.download, label: t("downloadmodal.download_button"), icon: <FaDownload size={18} /> },
    { path: ROUTES.instances, label: t("nav.versions"), icon: <FaList size={18} /> },
    { path: ROUTES.ataMc, label: "ATA MC", icon: <img src={ataIcon} alt="" className="h-5 w-5 rounded" /> },
    { path: ROUTES.about, label: t("nav.about"), icon: <FaInfoCircle size={18} /> },
    { path: ROUTES.settings, label: t("app.settings"), icon: <FaCog size={18} /> },
  ];

  return (
    <nav
      aria-label={t("audit.usability.main_nav")}
      className={`wails-no-drag fixed z-50 flex gap-1 ${LAYOUT.NAVBAR_BG} ${PLACES[layout] ?? ""}`}
    >
      {items.map((item) => {
        const active = isRouteActive(pathname, item.path);
        return (
          <button
            key={item.path}
            type="button"
            title={item.label}
            aria-label={item.label}
            aria-current={active ? "page" : undefined}
            disabled={navLocked}
            onClick={() => tryNavigate(item.path)}
            className={`flex min-h-10 min-w-10 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-xl px-1 disabled:opacity-50 ${
              active ? "bg-brand-500/15 text-brand-600 dark:text-brand-300" : "text-muted hover:bg-surface-secondary"
            }`}
          >
            {item.icon}
            {layout === "bottom" && <span className="px-2 text-[10px] font-semibold">{item.label}</span>}
          </button>
        );
      })}
      {themeMode !== "auto" && themeMode !== "schedule" && themeMode !== "system" && (
        <ThemeSwitcher isDisabled={navLocked} />
      )}
    </nav>
  );
}
