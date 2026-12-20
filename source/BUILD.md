# Building AirPlay PC

The application consists of the Windows desktop frontend and a separate UxPlay process. Use a Linux build host with Go 1.27, CMake, make, pkg-config, Python 3 and NASM. Use the UCRT build of LLVM-MinGW 20261202 and an MSYS2 UCRT64 prefix with the headers, import libraries and runtime DLLs listed in `msys2-packages.json`. The MSYS2 source package URLs there identify the supplied binaries. FFmpeg is built separately below.

The commands use absolute paths in `LLVM`, `MSYS_SDK`, `UXPLAY`, and `FFMPEG` for the toolchain, the directory containing `ucrt64`, and the two extracted source archives. Set `PACKAGE` to the absolute path of the AirPlay-PC directory.

For a Git checkout, `PACKAGE` is the repository root. The commands below build the frontend and AirPlay runtime. Android tools and fonts require separate staging; see the final section. Generated `.syso` files are not checked in.

## Frontend

From `source/frontend`:

```sh
"$LLVM/bin/x86_64-w64-mingw32-windres" -i receiver.rc -o resources_windows_amd64.syso -O coff
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags='-s -w -H windowsgui' -o "$PACKAGE/AirPlay-PC.exe" .
```

## AirPlay engine

Apply `source/uxplay-control.patch` to the included UxPlay source from commit `dcbeb072d537521037d9a3f99e9ce00cf0a93b71`. The patch normalizes two header names for Linux cross-compilation and adds status signals, output selection and shutdown over the child's standard-input pipe. It also keeps Apple-style PIN pairing separate from RTSP Digest password authentication and adds concise request logging. It uses UxPlay's built-in mDNS discovery and GStreamer renderers.

```sh
patch -d "$UXPLAY" -p1 < "$PACKAGE/source/uxplay-control.patch"
patch -d "$UXPLAY" -p1 < "$PACKAGE/source/windows-orientation.patch"
patch -d "$UXPLAY" -p1 < "$PACKAGE/source/windows-fps.patch"
export PKG_CONFIG_LIBDIR="$MSYS_SDK/ucrt64/lib/pkgconfig"
export PKG_CONFIG_SYSROOT_DIR="$MSYS_SDK"
export PKG_CONFIG_ALLOW_SYSTEM_LIBS=1
export PKG_CONFIG_PATH=''
cmake -S "$UXPLAY" -B uxplay-build \
  -DCMAKE_SYSTEM_NAME=Windows -DCMAKE_SYSTEM_PROCESSOR=x86_64 \
  -DCMAKE_C_COMPILER="$LLVM/bin/x86_64-w64-mingw32-clang" \
  -DCMAKE_CXX_COMPILER="$LLVM/bin/x86_64-w64-mingw32-clang++" \
  -DCMAKE_PREFIX_PATH="$MSYS_SDK/ucrt64" -DOPENSSL_ROOT_DIR="$MSYS_SDK/ucrt64" \
  -DOPENSSL_CRYPTO_LIBRARY="$MSYS_SDK/ucrt64/lib/libcrypto.dll.a" \
  -DCMAKE_C_FLAGS=-Wno-error=incompatible-function-pointer-types \
  -DCMAKE_BUILD_TYPE=Release -DCMAKE_EXE_LINKER_FLAGS='-static-libstdc++ -Wl,--dynamicbase,--nxcompat' \
  -DNO_MARCH_NATIVE=ON -DUSE_DNS_SD=OFF
cmake --build uxplay-build --parallel
```

## FFmpeg and runtime files

Build the bundled FFmpeg 9.1 in an empty out-of-tree build directory. Set `FFMPEG_PREFIX` to the desired absolute install path.

```sh
"$FFMPEG/configure" --prefix="$FFMPEG_PREFIX" --enable-cross-compile \
  --target-os=mingw32 --arch=x86_64 --cross-prefix="$LLVM/bin/x86_64-w64-mingw32-" \
  --cc="$LLVM/bin/x86_64-w64-mingw32-clang" --cxx="$LLVM/bin/x86_64-w64-mingw32-clang++" \
  --disable-all --disable-autodetect --enable-shared --disable-static \
  --disable-programs --disable-doc --enable-w32threads \
  --enable-avcodec --enable-avformat --enable-avfilter --enable-avutil \
  --enable-swresample --enable-swscale --enable-decoder=aac,alac,h264,hevc \
  --enable-parser=aac,h264,hevc
make -j8 install
```

From the parent of `uxplay-build`, stage into an empty runtime directory:

```sh
python3 "$PACKAGE/source/package_runtime.py" \
  "$MSYS_SDK/ucrt64" "$LLVM" uxplay-build/uxplay.exe "$PACKAGE/runtime" \
  --ffmpeg-prefix "$FFMPEG_PREFIX"
```

The libraries are dynamically loaded. The frontend can be rebuilt independently, and compatible versions of the runtime DLLs can be substituted.

## Android and fonts

`package_runtime.py` does not install Android tools. For local use, obtain a compatible Windows x64 bundle from the [official scrcpy releases](https://github.com/Genymobile/scrcpy/releases). Place the contents of its extracted program directory directly in `$PACKAGE/runtime/android/`. Keep `scrcpy.exe`, its matching `scrcpy-server`, `adb.exe`, supporting DLLs and notices together. Do not nest another versioned folder in `android/`.

The original package used `runtime/fonts/OpenSans-Regular.ttf` and `runtime/fonts/OpenSans-Semibold.ttf`. Supply those files separately if desired, with the notices for the actual font release used.

The bundled scrcpy executable identifies itself as 5.0.1. Its provenance is not recorded in the original build manifest. Before distributing a Windows package, record the actual versions, sources, checksums and redistribution terms for the included binaries, fonts and dependencies. The source checkout alone does not reproduce that bundle byte for byte.

## Graphite 1.0.0

PNG artwork in source/frontend/graphite is embedded. To regenerate it from SVG with Inkscape, run sh graphite/build.sh from source/frontend. Graphite.png is a layout preview.

## UI languages

The Windows frontend was built with Go 1.27.5. The language selector changes text on the UI thread. All translations are compiled into the executable. Ordering in translations.go matches locales in language.go. To check coverage and preference persistence on Linux, run the following from source/frontend.

    GUIDE_OUTPUT=../../Help.html go test -count=1 -buildvcs=false language.go translations.go language_test.go art.go art_test.go qr.go qr_test.go guide.go guide_test.go
    GOOS=windows GOARCH=amd64 go vet -buildvcs=false ./...

The Windows ZIP includes the original resource object. For a source-only checkout, generate it using the command above. The receiver and Android runtimes are unchanged from the supplied 1.4.4 package.

The QR encoder is vendored in source/frontend/vendor. Use the included go.mod, go.sum and vendor directory. QR discovery uses the bundled adb.exe.

The native guide embeds guide.txt and uses locales in language.go order. TestGuide also exports the offline HTML guide when GUIDE_OUTPUT is set.
