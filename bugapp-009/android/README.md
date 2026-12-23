# BUGAPP-009 — Android (Go)

The Ninth Leg as a real, installable Android app, written in Go with
[Gio](https://gioui.org) v0.7.1. A little bug has woken up with a
ninth leg — a golden one, right in the middle. Tap the flashing leg
(buttons 1–9, with 9 in gold in the middle, or tap the bug) as the
beat ring closes to help them walk; Perfect/Good/Wobbly judgements,
combo, score and a wobble meter that topples them if it fills.
Dance mode speeds up the beat, doubles points and turns on the disco
lights. Bugs are free !!!

- Package id: `org.bugworld.bugapp009`
- App label: `BUGAPP-009`
- minSdk 24 (Android 7.0+), targetSdk 34
- Architectures: arm64-v8a + armeabi-v7a
- Debug-signed (sideload install; not a Play Store release key)

## Rebuild

Toolchains live under `~/workspace/tools/` (Go, Temurin JDK 17,
Android SDK platform 34 / build-tools 34.0.0 / NDK r26d), all free.

```sh
export PATH=$HOME/workspace/tools/go/bin:$HOME/workspace/tools/jdk17/bin:$PATH
export TMPDIR=$HOME/workspace/tools/tmp-w4 GOCACHE=$HOME/workspace/tools/gocache-w4
export JAVA_HOME=$HOME/workspace/tools/jdk17
export ANDROID_SDK_ROOT=$HOME/workspace/tools/android-sdk
~/go/bin/gogio -target android -arch arm64,arm \
  -appid org.bugworld.bugapp009 -name BUGAPP-009 -version 1.0.0.1 \
  -minsdk 24 -targetsdk 34 -o ../files/BUGAPP-009.apk .
```

Note: `/tmp` on this machine is a 512 MB tmpfs — keep `TMPDIR` and
`GOCACHE` under the workspace or builds run out of space.
