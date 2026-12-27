import { useState, useEffect } from "react";
import {
  THEMES,
  hexToRgb,
  generateTheme,
  getAccentForeground,
  getAccentHover,
  getReadableAccent,
} from "@/constants/themes";

export const useThemeColors = (resolvedTheme: string | undefined) => {
  const [atdTheme, setAtdTheme] = useState(() => localStorage.getItem("app.atdTheme") !== "false");
  useEffect(() => {
    const update = () => setAtdTheme(localStorage.getItem("app.atdTheme") !== "false");
    window.addEventListener("atd-theme-changed", update);
    return () => window.removeEventListener("atd-theme-changed", update);
  }, []);
  const [themeColorsReady, setThemeColorsReady] = useState<boolean>(false);
  const [lightThemeColor, setLightThemeColor] = useState<string>(() => {
    try {
      const saved = localStorage.getItem("app.lightThemeColor");
      if (saved) return saved;
      const old = localStorage.getItem("app.themeColor");
      if (old === "rose") return "pink";
      return old || "amber";
    } catch {
      return "amber";
    }
  });

  const [lightCustomThemeColor, setLightCustomThemeColor] = useState<string>(
    () => {
      try {
        return (
          localStorage.getItem("app.lightCustomThemeColor") ||
          localStorage.getItem("app.customThemeColor") ||
          "#f59e0b"
        );
      } catch {
        return "#f59e0b";
      }
    },
  );

  const [darkThemeColor, setDarkThemeColor] = useState<string>(() => {
    try {
      const saved = localStorage.getItem("app.darkThemeColor");
      if (saved) return saved;
      const old = localStorage.getItem("app.themeColor");
      if (old === "rose") return "pink";
      return old || "amber";
    } catch {
      return "amber";
    }
  });

  const [darkCustomThemeColor, setDarkCustomThemeColor] = useState<string>(
    () => {
      try {
        return (
          localStorage.getItem("app.darkCustomThemeColor") ||
          localStorage.getItem("app.customThemeColor") ||
          "#f59e0b"
        );
      } catch {
        return "#f59e0b";
      }
    },
  );

  useEffect(() => {
    const handler = () => {
      try {
        const lightColor =
          localStorage.getItem("app.lightThemeColor") ||
          localStorage.getItem("app.themeColor") ||
          "amber";
        setLightThemeColor(lightColor);
        const lightCustom =
          localStorage.getItem("app.lightCustomThemeColor") ||
          localStorage.getItem("app.customThemeColor") ||
          "#f59e0b";
        setLightCustomThemeColor(lightCustom);

        const darkColor =
          localStorage.getItem("app.darkThemeColor") ||
          localStorage.getItem("app.themeColor") ||
          "amber";
        setDarkThemeColor(darkColor);
        const darkCustom =
          localStorage.getItem("app.darkCustomThemeColor") ||
          localStorage.getItem("app.customThemeColor") ||
          "#f59e0b";
        setDarkCustomThemeColor(darkCustom);
      } catch {}
    };
    window.addEventListener("app-theme-changed", handler);
    return () => window.removeEventListener("app-theme-changed", handler);
  }, []);

  useEffect(() => {
    const isDark = resolvedTheme === "dark";
    const currentColor = isDark ? darkThemeColor : lightThemeColor;
    const currentCustomColor = isDark
      ? darkCustomThemeColor
      : lightCustomThemeColor;

    let theme = THEMES[currentColor];
    if (currentColor === "custom") {
      theme = generateTheme(currentCustomColor);
    }
    if (atdTheme) theme = generateTheme("#168bd2");
    if (!theme) theme = THEMES.emerald;

    const root = document.documentElement;

    Object.keys(theme).forEach((key) => {
      const k = Number(key);
      root.style.setProperty(`--theme-${k}`, hexToRgb(theme[k]));
    });
    root.style.setProperty("--theme-solid", theme[500]);
    root.style.setProperty("--theme-solid-hover", getAccentHover(theme[500]));
    root.style.setProperty("--theme-solid-foreground", getAccentForeground(theme[500]));
    for (const [mode, surface] of [["light", "#f4f4f5"], ["dark", "#27272a"]]) {
      root.style.setProperty(`--theme-text-${mode}`, getReadableAccent(theme[500], surface));
      root.style.setProperty(`--theme-heading-${mode}`, getReadableAccent(theme[500], surface, 3.1));
    }
    setThemeColorsReady(true);
  }, [
    resolvedTheme,
    atdTheme,
    lightThemeColor,
    lightCustomThemeColor,
    darkThemeColor,
    darkCustomThemeColor,
  ]);

  return { themeColorsReady };
};
