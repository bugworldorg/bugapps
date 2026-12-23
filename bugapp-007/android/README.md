# BUGAPP-007 — Android (Go)

Licence 007 to Crawl as a real, installable Android app, written in Go
with [Gio](https://gioui.org) v0.7.1. Agent Beetle, licence 007, sneaks
past patrolling guard ants and sweeping searchlights to steal the Pollen
Codes from the vault, then reaches the extraction leaf. Vision cones fill
the detection meter; bushes hide you. Three lives, and each mission adds
guards and faster lights. Tap or drag to crawl. Bugs are free !!!

- Package id: `org.bugworld.bugapp007`
- App label: `BUGAPP-007`
- minSdk 24 (Android 7.0+), targetSdk 34
- Architectures: arm64-v8a + armeabi-v7a
- Debug-signed (sideload install; not a Play Store release key)

## Rebuild

Toolchains live under `~/workspace/tools/` (Go, Temurin JDK 17,
Android SDK platform 34 / build-tools 34.0.0 / NDK r26d), all free.

```sh
export PATH=$HOME/workspace/tools/go/bin:$HOME/workspace/tools/jdk17/bin:$PATH
export TMPDIR=$HOME/workspace/tools/tmp-w3 GOCACHE=$HOME/workspace/tools/gocache-w3
export JAVA_HOME=$HOME/workspace/tools/jdk17
export ANDROID_SDK_ROOT=$HOME/workspace/tools/android-sdk
~/go/bin/gogio -target android -arch arm64,arm \
  -appid org.bugworld.bugapp007 -name BUGAPP-007 -version 1.0.0.1 \
  -minsdk 24 -targetsdk 34 -o ../files/BUGAPP-007.apk .
```

Note: `/tmp` on this machine is a 512 MB tmpfs — keep `TMPDIR` and
`GOCACHE` under the workspace or builds run out of space.
