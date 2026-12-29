"""Writes the Glauss Studios CurseForge key (env CURSEFORGE_API_KEY) into the
build. The key of the upstream project is never shipped: CurseForge keys may not
be shared, so without our own key the file is left empty."""
import base64
import os
import pathlib

key = os.environ.get("CURSEFORGE_API_KEY", "").strip()
data = bytes(b ^ 0xAF for b in base64.b64encode(key.encode())) if key else b""
pathlib.Path(__file__).resolve().parents[2].joinpath("internal/curseforge/apikey.bin").write_bytes(data)
print("CurseForge key: " + ("included" if key else "none"))
