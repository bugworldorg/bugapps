# BUGAPP-003 — Android (Go)

The Department of Unnecessary Bug Inventions as a real, installable
Android app, written in Go with [Gio](https://gioui.org) v0.7.1.
Combine a power source (hamster wheel, sneeze engine…), a mechanism
(whirlygig rotor, tiny umbrella…) and a purpose (polishing moonbeams…),
press INVENT! and the Department issues your gadget a name and model
number on the blueprint bench. Stamp it APPROVED — one time in eight
it is rejected as "too useful" — and it is filed in the ledger with a
running count. Tapping the blueprint also invents/stamps.
Bugs are free !!!

- Package id: `org.bugworld.bugapp003`
- App label: `BUGAPP-003`
- minSdk 24 (Android 7.0+), targetSdk 34
- Architectures: arm64-v8a + armeabi-v7a
- Debug-signed (sideload install; not a Play Store release key)
- Launcher icon `appicon.png` generated with Python/Pillow (drawing
  script, no external assets).

## Rebuild

Toolchains live under `~/workspace/tools/` (Go, Temurin JDK 17,
Android SDK platform 34 / build-tools 34.0.0 / NDK r26d), all free.
The `tmp-w1`/`gocache-w1` cache dirs below were this build worker's own
isolated caches; any writable dirs under the workspace are interchangeable.

```sh
export PATH=$HOME/workspace/tools/go/bin:$HOME/workspace/tools/jdk17/bin:$PATH
export TMPDIR=$HOME/workspace/tools/tmp-w1 GOCACHE=$HOME/workspace/tools/gocache-w1
export JAVA_HOME=$HOME/workspace/tools/jdk17
export ANDROID_SDK_ROOT=$HOME/workspace/tools/android-sdk
mkdir -p "$TMPDIR" "$GOCACHE" ../files
~/go/bin/gogio -target android -arch arm64,arm \
  -appid org.bugworld.bugapp003 -name BUGAPP-003 -version 1.0.0.1 \
  -minsdk 24 -targetsdk 34 -o ../files/BUGAPP-003.apk .
```

Note: `/tmp` on this machine is a 512 MB tmpfs — keep `TMPDIR` and
`GOCACHE` under the workspace or builds run out of space.
