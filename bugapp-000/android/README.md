# BUGAPP-000 — Android (Go)

The Bug Garden as a real, installable Android app, written in Go with
[Gio](https://gioui.org) v0.7.1. Tap the garden (or "Release 1") to release
numbered, named bugs that wander the garden; "Release 10" for ten at once;
"Dance!" makes them dance; counter and progress bar run toward 1,000.
Bugs are free !!!

- Package id: `org.bugworld.bugapp000`
- App label: `BUGAPP-000`
- minSdk 24 (Android 7.0+), targetSdk 34
- Architectures: arm64-v8a + armeabi-v7a
- Debug-signed (sideload install; not a Play Store release key)

## Rebuild

Toolchains live under `~/workspace/tools/` (Go, Temurin JDK 17,
Android SDK platform 34 / build-tools 34.0.0 / NDK r26d), all free.

```sh
export PATH=$HOME/workspace/tools/go/bin:$HOME/workspace/tools/jdk17/bin:$PATH
export TMPDIR=$HOME/workspace/tools/tmp GOCACHE=$HOME/workspace/tools/gocache
export JAVA_HOME=$HOME/workspace/tools/jdk17
export ANDROID_SDK_ROOT=$HOME/workspace/tools/android-sdk
go install gioui.org/cmd/gogio@v0.7.1
~/go/bin/gogio -target android -arch arm64,arm \
  -appid org.bugworld.bugapp000 -name BUGAPP-000 -version 1.0.0.1 \
  -minsdk 24 -targetsdk 34 -o ../files/BUGAPP-000.apk .
```

Note: `/tmp` on this machine is a 512 MB tmpfs — keep `TMPDIR` and
`GOCACHE` under the workspace or builds run out of space.
