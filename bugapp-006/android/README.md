# BUGAPP-006 — Android (Go)

Department of Tiny Deliveries as a real, installable Android app, written
in Go with [Gio](https://gioui.org) v0.7.1. Steer the postie beetle: collect
each tiny parcel from the Tiny Depot, read its address (1 Acorn Lane,
2 Pebble Row, 3 Clover Court, 4 Bramble Way, 5 Toadstool Terrace,
6 Dandelion Drive), and deliver it to the matching house before the
90-second shift clock runs out. Correct deliveries score 100 and add
6 seconds; a wrong doorstep costs 25. Tap or drag to steer.
Bugs are free !!!

- Package id: `org.bugworld.bugapp006`
- App label: `BUGAPP-006`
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
  -appid org.bugworld.bugapp006 -name BUGAPP-006 -version 1.0.0.1 \
  -minsdk 24 -targetsdk 34 -o ../files/BUGAPP-006.apk .
```

Note: `/tmp` on this machine is a 512 MB tmpfs — keep `TMPDIR` and
`GOCACHE` under the workspace or builds run out of space.
