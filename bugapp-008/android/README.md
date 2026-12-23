# BUGAPP-008 — Android (Go)

The Infinity 8 Grand Prix as a real, installable Android app, written
in Go with [Gio](https://gioui.org) v0.7.1. Eight bugs — including
Turbo Trevor the snail — race three laps of a figure-eight (infinity)
track under the moon. Pick your racer, tap CHEER (or the track) to
boost them, and watch out for banana skins that spin racers out.
Live positions, lap counter and finish order included.
Bugs are free !!!

- Package id: `org.bugworld.bugapp008`
- App label: `BUGAPP-008`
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
  -appid org.bugworld.bugapp008 -name BUGAPP-008 -version 1.0.0.1 \
  -minsdk 24 -targetsdk 34 -o ../files/BUGAPP-008.apk .
```

Note: `/tmp` on this machine is a 512 MB tmpfs — keep `TMPDIR` and
`GOCACHE` under the workspace or builds run out of space.
