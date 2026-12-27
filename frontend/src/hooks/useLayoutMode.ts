import { useState, useEffect } from "react";
import { readNavLayout } from "@/constants/navLayouts";

export const useLayoutMode = () => {
  const [layoutMode, setLayoutMode] = useState(readNavLayout);

  useEffect(() => {
    const handler = () => setLayoutMode(readNavLayout());
    window.addEventListener("app-layout-changed", handler);
    return () => window.removeEventListener("app-layout-changed", handler);
  }, []);

  return { layoutMode };
};
