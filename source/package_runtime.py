"""Stage the receiver and its Windows DLLs from an extracted MSYS2 UCRT64 prefix."""

import argparse
from pathlib import Path
import re
import shutil
import subprocess

PLUGINS = (
    "app", "audioconvert", "audioresample", "autodetect", "coreelements", "d3d", "d3d11",
    "directsound", "level", "libav", "playback", "typefindfunctions", "videoconvertscale", "videofilter",
    "videoparsersbad", "volume", "wasapi",
)


def stage(sdk, llvm, engine, runtime, ffmpeg_prefix):
    lib_dir = runtime / "bin"
    plugin_dir = runtime / "plugins"
    lib_dir.mkdir(parents=True, exist_ok=True)
    plugin_dir.mkdir(parents=True, exist_ok=True)

    runtime_dlls = {p.name.lower(): p for p in (sdk / "bin").glob("*.dll")}
    llvm_dlls = llvm / "x86_64-w64-mingw32" / "bin"
    for dll in llvm_dlls.glob("*.dll"):
        runtime_dlls.setdefault(dll.name.lower(), dll)

    if ffmpeg_prefix is not None:
        runtime_dlls.update({p.name.lower(): p for p in (ffmpeg_prefix / "bin").glob("*.dll")})

    entries = [
        (engine, lib_dir / "uxplay.exe"),
        (sdk / "libexec/gstreamer-1.0/gst-plugin-scanner.exe", lib_dir / "gst-plugin-scanner.exe"),
    ]
    for plugin in PLUGINS:
        filename = f"libgst{plugin}.dll"
        entries.append((sdk / "lib/gstreamer-1.0" / filename, plugin_dir / filename))

    seen = set()
    system_imports = set()
    while entries:
        source, target = entries.pop()
        if target.name.lower() in seen:
            continue
        seen.add(target.name.lower())
        shutil.copy2(source, target)
        imports = subprocess.check_output(
            [llvm / "bin/llvm-readobj", "--coff-imports", source], text=True,
        )
        for dll in re.findall(r"^\s+Name: (.+\.dll)$", imports, re.I | re.M):
            dependency = runtime_dlls.get(dll.lower())
            if dependency is None:
                system_imports.add(dll.lower())
            else:
                entries.append((dependency, lib_dir / dependency.name))

    (lib_dir / "receiver.conf").write_text("# AirPlay PC passes its settings on the command line.\n", encoding="ascii")
    return sorted(system_imports)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("sdk", "llvm", "engine", "runtime"):
        parser.add_argument(name, type=Path)
    parser.add_argument("--ffmpeg-prefix", type=Path)
    print("\n".join(stage(**vars(parser.parse_args()))))
