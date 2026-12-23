# BUGAPP-002 — Android (Go)

The Beetle Bandstand as a real, installable Android app, written in Go
with [Gio](https://gioui.org) v0.7.1. Five beetles — Bongo (drum),
Toots (trumpet), Maestro (piano), Fiddler (violin) and Plink (banjo) —
perform on a park bandstand at dusk. Tap a beetle or its instrument and
it bounces, sparkles burst and musical notes float up (visual music;
no audio). "Encore!" lets the band play itself. Bugs are free !!!

- Package id: `org.bugworld.bugapp002`
- App label: `BUGAPP-002`
- minSdk 24 (Android 7.0+), targetSdk 34
- Architectures: arm64-v8a + armeabi-v7a
- Debug-signed (sideload install; not a Play Store release key)
- Launcher icon `appicon.png` generated with Python/Pillow (stdlib-style
  drawing script, no external assets).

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
  -appid org.bugworld.bugapp002 -name BUGAPP-002 -version 1.0.0.1 \
  -minsdk 24 -targetsdk 34 -o ../files/BUGAPP-002.apk .
```

Note: `/tmp` on this machine is a 512 MB tmpfs — keep `TMPDIR` and
`GOCACHE` under the workspace or builds run out of space.
