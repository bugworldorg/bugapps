# BUGAPP-005 — Android (Go)

The Ministry of Silly Antennae as a real, installable Android app,
written in Go with [Gio](https://gioui.org) v0.7.1. You are the
Minister: twelve petitioner bugs present silly antennae requests and
you stamp each one APPROVED, DENIED or MOONLIT. Petition five is
That Old Dashed Slug, finally getting her audience. Tap a petitioner
to hear their plea. After twelve, a certificate gives the tally and
the Ministry's verdict. Bugs are free !!!

- Package id: `org.bugworld.bugapp005`
- App label: `BUGAPP-005`
- minSdk 24 (Android 7.0+), targetSdk 34
- Architectures: arm64-v8a + armeabi-v7a
- Debug-signed (sideload install; not a Play Store release key)

## Rebuild

Toolchains live under `~/workspace/tools/` (Go, Temurin JDK 17,
Android SDK platform 34 / build-tools 34.0.0 / NDK r26d), all free.

```sh
export PATH=$HOME/workspace/tools/go/bin:$HOME/workspace/tools/jdk17/bin:$PATH
export TMPDIR=$HOME/workspace/tools/tmp-w2 GOCACHE=$HOME/workspace/tools/gocache-w2
export JAVA_HOME=$HOME/workspace/tools/jdk17
export ANDROID_SDK_ROOT=$HOME/workspace/tools/android-sdk
mkdir -p ../files
~/go/bin/gogio -target android -arch arm64,arm \
  -appid org.bugworld.bugapp005 -name BUGAPP-005 -version 1.0.0.1 \
  -minsdk 24 -targetsdk 34 -o ../files/BUGAPP-005.apk .
```

Note: `/tmp` on this machine is a 512 MB tmpfs — keep `TMPDIR` and
`GOCACHE` under the workspace or builds run out of space.
