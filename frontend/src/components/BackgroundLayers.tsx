import atdClouds from "@/assets/images/atd-clouds.webp";
import { getFitStyles } from "@/hooks/useBackgroundImage";
import type { BackgroundState } from "@/utils/BackgroundContext";
import type { AppearanceMode } from "@/utils/backgroundAppearance";

export const BackgroundLayers = ({
  background,
  mode,
}: {
  background: BackgroundState;
  mode: AppearanceMode;
}) => {
  const {
    bgData,
    backgroundFitMode,
    backgroundBlur,
    backgroundBrightness,
    backgroundOpacity,
  } = background;
  const baseMode =
    mode === "light"
      ? background.lightBackgroundBaseMode
      : background.darkBackgroundBaseMode;
  const baseColor =
    mode === "light"
      ? background.lightBackgroundBaseColor
      : background.darkBackgroundBaseColor;
  const baseOpacity =
    mode === "light"
      ? background.lightBackgroundBaseOpacity
      : background.darkBackgroundBaseOpacity;
  if (background.atdTheme) return (
    <div className="wallpaper-layers" aria-hidden="true">
      <div className="absolute inset-0 bg-cover bg-center" style={{ backgroundImage: `url(${atdClouds})` }} />
      <div className="absolute inset-0" style={{ background: mode === "dark" ? "rgba(8, 28, 54, .60)" : "rgba(235, 248, 255, .35)" }} />
      <div className="wallpaper-scrim absolute inset-0" />
    </div>
  );
  return (
    <div className="wallpaper-layers" aria-hidden="true">
      {baseMode !== "none" && (
        <div
          className="absolute inset-0"
          style={{
            backgroundColor:
              baseMode === "theme"
                ? `rgb(var(--theme-${mode === "light" ? "50" : "900"}))`
                : baseColor,
            opacity: baseOpacity / 100,
          }}
        />
      )}
      {bgData && backgroundOpacity > 0 && (
        <>
          <div
            className="wallpaper-image absolute"
            style={{
              // Extend the filtered layer so blur does not expose a pale frame.
              inset: -backgroundBlur * 2,
              backgroundImage: `url(${JSON.stringify(bgData)})`,
              ...getFitStyles(backgroundFitMode),
              filter: `blur(${backgroundBlur}px) brightness(${backgroundBrightness}%)`,
              opacity: backgroundOpacity / 100,
            }}
          />
          <div className="wallpaper-scrim absolute inset-0" />
        </>
      )}
    </div>
  );
};
