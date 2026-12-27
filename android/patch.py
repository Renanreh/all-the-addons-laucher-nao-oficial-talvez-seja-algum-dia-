"""Turns a pinned LeviLaunchroid checkout into the All the Addons test build.
Usage: python3 patch.py <checkout>. Fails loudly if the upstream code changed."""
import json, pathlib, re, sys
from PIL import Image

root = pathlib.Path(sys.argv[1])
here = pathlib.Path(__file__).resolve().parent
main = root / "app/src/main"
java = main / "java/org/levimc/launcher"
NAME = "All the Addons"

def sub(path, pattern, repl, count=1):
    text = path.read_text(encoding="utf-8")
    new, n = re.subn(pattern, repl, text, count=count)
    if not n:
        sys.exit(f"patch failed: {pattern!r} not found in {path}")
    path.write_text(new, encoding="utf-8")

# 1. Discord needs a private SDK: keep the class API, do nothing.
(java / "core/discord/DiscordPresenceNative.java").unlink()
(java / "core/discord/DiscordPresence.java").write_text("""package org.levimc.launcher.core.discord;

import android.app.Application;

/** Disabled in the All the Addons build (no Discord SDK). */
public final class DiscordPresence {
    private DiscordPresence() {}
    public static void initialize(Application application) {}
    public static boolean isConfigured() { return false; }
    public static void refresh() {}
    public static void shutdown() {}
}
""", encoding="utf-8")
gradle = root / "app/build.gradle"
sub(gradle, r"[ \t]*implementation files\('libs/discord_partner_sdk\.aar'\)\n", "")

# 2. Firebase: placeholder project, nothing collected or uploaded.
(root / "app/google-services.json").write_text(json.dumps({
    "project_info": {"project_number": "000000000000", "project_id": "placeholder",
                     "storage_bucket": "placeholder.appspot.com"},
    "client": [{"client_info": {"mobilesdk_app_id": "1:000000000000:android:0000000000000000",
                                "android_client_info": {"package_name": "org.levimc.launcher"}},
                "oauth_client": [], "api_key": [{"current_key": "AIzaSyPlaceholderKey000000000000000000"}],
                "services": {"appinvite_service": {"other_platform_oauth_client": []}}}],
    "configuration_version": "1"}), encoding="utf-8")
sub(gradle, r"(mappingFileUploadEnabled|nativeSymbolUploadEnabled) true", r"\1 false", count=0)
sub(main / "AndroidManifest.xml", r"(<application\b[^>]*>)", r"""\1
        <meta-data android:name="firebase_analytics_collection_deactivated" android:value="true" />
        <meta-data android:name="firebase_crashlytics_collection_enabled" android:value="false" />""")

# 3. Version, and no self-update back to the original app.
sub(gradle, r"versionName getGitTag\(\)", 'versionName "1.0-teste"')
updater = java / "util/GithubReleaseUpdater.java"
for method in ("checkUpdate", "checkUpdateOnLaunch"):
    sub(updater, rf"(public void {method}\(\)\s*\{{)", r"\1\n        if (Boolean.TRUE) return; // disabled: own build")

# 4. Visible name, keeping credit to the original.
for strings in (main / "res").glob("values*/strings*.xml"):
    text = strings.read_text(encoding="utf-8")
    text = re.sub(r'(<string name="app_name">)[^<]*(</string>)', rf"\g<1>{NAME}\g<2>", text)
    text = re.sub(r'(<string name="eula_(?:title|message)">.*?)</string>',
                  lambda m: m.group(1).replace("LeviLauncher", NAME) +
                  ("\\n\\nBased on LeviLauncher by LiteLDev (Apache-2.0), modified in 2026."
                   if 'eula_message' in m.group(1) else "") + "</string>", text, flags=re.S)
    strings.write_text(text, encoding="utf-8")

# 5. Logo.
logo = Image.open(here / "icon.png").convert("RGBA")
done = 0
for png in (main / "res").glob("drawable*/ic_leaf_logo.png"):
    size = max(Image.open(png).size)
    logo.resize((size, size), Image.LANCZOS).save(png)
    done += 1
if not done:
    sys.exit("patch failed: launcher icons not found")
# 6. ATD theme: cloud wallpaper on first run and amber accent (both can be changed in the app).
(main / "assets").mkdir(exist_ok=True)
(main / "assets/atd_clouds.webp").write_bytes((here / "atd_clouds.webp").read_bytes())
sub(java / "util/ThemePalette.java", r"DEFAULT_ACCENT = 0xFF10B981;", "DEFAULT_ACCENT = 0xFFF59E0B;")
personal = java / "util/PersonalizationManager.java"
sub(personal, r"(this\.prefs = this\.context\.getSharedPreferences\(PREFS_NAME, Context\.MODE_PRIVATE\);\n)",
    r"\1        applyAtdThemeOnce();\n")
sub(personal, r"(    public static boolean isSnowfallSeason)", """    private void applyAtdThemeOnce() {
        if (prefs.getBoolean("atd_theme_init", false)) return;
        SharedPreferences.Editor editor = prefs.edit().putBoolean("atd_theme_init", true);
        if (!prefs.contains(KEY_BG_IMAGE_PATH)) {
            File directory = new File(context.getFilesDir(), "personalization");
            directory.mkdirs();
            File clouds = new File(directory, "atd_clouds.webp");
            try (InputStream input = context.getAssets().open("atd_clouds.webp");
                 FileOutputStream output = new FileOutputStream(clouds)) {
                byte[] buffer = new byte[65536];
                int count;
                while ((count = input.read(buffer)) != -1) output.write(buffer, 0, count);
                editor.putString(KEY_BG_IMAGE_PATH, clouds.getAbsolutePath())
                        .putString(KEY_BG_MEDIA_TYPE, "image");
            } catch (IOException ignored) {
                return;
            }
        }
        editor.apply();
    }

\\1""")

# 7. "Modo FPS": a button in the game options editor that lowers heavy graphics settings.
options = java / "ui/activities/OptionsEditorActivity.java"
sub(options, r"(binding\.saveButton\.setOnClickListener\(v -> saveChanges\(false\)\);\n)",
    r"\1        addFpsButton();\n")
sub(options, r"(    private void showCategories\(\))", """    private void addFpsButton() {
        MaterialButton button = new MaterialButton(this);
        button.setText("Modo FPS");
        button.setOnClickListener(v -> applyFpsPreset());
        android.view.ViewGroup header = (android.view.ViewGroup) binding.saveButton.getParent();
        header.addView(button, header.indexOfChild(binding.saveButton));
    }

    private void applyFpsPreset() {
        if (loading || saving) return;
        String[][] preset = {
                {"gfx_viewdistance", "80"}, {"graphics_mode", "0"}, {"gfx_fancygraphics", "0"},
                {"gfx_smoothlighting", "0"}, {"gfx_fancyskies", "0"}, {"gfx_transparentleaves", "0"},
                {"gfx_bubbleparticles", "0"}, {"render_clouds", "0"}, {"gfx_msaa", "1"}};
        int changed = 0;
        for (OptionProperty property : allProperties) {
            for (String[] entry : preset) {
                if (!entry[0].equals(property.getKey()) || entry[1].equals(property.getValue())) continue;
                // Never raise a view distance that is already lower.
                if ("gfx_viewdistance".equals(entry[0])) {
                    try {
                        if (Integer.parseInt(property.getValue()) <= 80) continue;
                    } catch (NumberFormatException ignored) {
                    }
                }
                property.setValue(entry[1]);
                optionsEditor.setValue(property.getKey(), entry[1]);
                changed++;
            }
        }
        if (changed == 0) {
            Toast.makeText(this, "Nada para mudar: abra o jogo uma vez antes.", Toast.LENGTH_LONG).show();
            return;
        }
        updateDirtyState();
        filterProperties();
        saveChanges(false);
    }

\\1""")

# 8. Creator notice: always shown on the download screen, in Portuguese too.
notice = java / "ui/dialogs/DownloadCreatorNotice.java"
sub(notice, r" \|\| preferences\(activity\)\.getBoolean\(HIDE_NOTICE, false\)", "")
sub(notice, r"(footer\.addView\(rememberChoice,[^\n]*\n[^\n]*\n)", r"\1        rememberChoice.setVisibility(View.GONE);\n")
(main / "res/values-pt").mkdir(exist_ok=True)
(main / "res/values-pt/strings_creator_notice.xml").write_text("""<?xml version="1.0" encoding="utf-8"?>
<resources>
    <string name="creator_notice_label">ANTES DE GRAVAR</string>
    <string name="creator_notice_title">Aviso para youtubers</string>
    <string name="creator_notice_headline">Não mostre a tela de Downloads nos seus vídeos.</string>
    <string name="creator_notice_risk">Mostrar esta tela ou falar sobre trocar de versão do Minecraft no Android pode ser confundido com download não autorizado, mesmo que o jogo seja baixado legalmente pela Google Play. Isso pode levar à remoção do vídeo ou a um strike no canal.</string>
    <string name="creator_notice_ownership">Só é possível baixar o Minecraft com uma conta Google que comprou o jogo.</string>
    <string name="creator_notice_source_text">O download é feito direto da Google Play, com a sua conta. O código abaixo mostra como funciona.</string>
    <string name="creator_notice_source_link">Ver o código</string>
    <string name="creator_notice_remember">Não mostrar de novo</string>
    <string name="creator_notice_acknowledge">Entendi</string>
</resources>
""", encoding="utf-8")

# 9. No update button: this build does not update itself.
sub(java / "ui/activities/SettingsActivity.java",
    r"findViewById\(R\.id\.btn_check_update\)\.setOnClickListener\(v -> handleUpdateButtonClick\(\)\);",
    "findViewById(R.id.btn_check_update).setVisibility(View.GONE);")

# A full-color logo would become a solid square as a themed icon.
for xml in (main / "res").glob("mipmap*/ic_launcher*.xml"):
    xml.write_text(re.sub(r"\s*<monochrome>.*?</monochrome>", "", xml.read_text(encoding="utf-8"), flags=re.S), encoding="utf-8")
print(f"Patched: {NAME}, {done} icons")
