# All the Addons Launcher

Modified version of LeviLauncher (https://github.com/LiteLDev/LeviLauncher),
Copyright (c) 2024-2026 LeviMC and the LeviLauncher authors.
Licensed under GPL-3.0-only (see COPYING and THIRD_PARTY_NOTICES). No warranty.

## Changes made on 2026-12-26
- Renamed the application and executable.
- New logo and icons.
- Default accent color changed to amber.
- Attribution footer and About page notice.
- Self-update turned off (it would install upstream LeviLauncher).
- Added a Windows packaging workflow.

Data folders, instance lock and internal identifiers keep the LeviLauncher
names, so existing settings and instances carry over.

## Changes made on 2026-12-27
- "Criar Pack": packs of mods and addons with compatibility checks.
- Built-in main menu resource pack (optional, in Appearance settings).

## Interface update (2026-12-27)
- Single-image wallpaper picker (PNG/JPG/WebP) and reset to default
- Seven navigation layout presets
- ATA MC tab to toggle and install the C++ mods of the selected instance

## Glauss Studios update (December 2026)

- Home buttons for LeviMC and CurseForge; the Criar Pack screens were removed.
- Performance mode (lighter graphics options and higher process priority).
- CurseForge addons installed by the launcher are updated every five days.
  This needs a Glauss Studios CurseForge key; the upstream key is not shipped.
- Upstream self-update disabled, own installer identity.
