# Kiniri Android

Minimal Jetpack Compose wrapper that loads the Kiniri web UI in a full-screen
WebView. The target URL is editable from the in-app settings screen and
persisted in DataStore.

## Build

Open `apps/android` in Android Studio (Giraffe or newer) and let it sync
Gradle. To build from the CLI:

```sh
cd apps/android
./gradlew assembleDebug
```

A Gradle wrapper isn't checked in. Run `gradle wrapper --gradle-version 8.9`
once on first checkout to generate it.

## Defaults

- `min SDK`: 28
- `target SDK`: 35
- Default URL: `http://10.0.2.2:3000` (the host machine, from the Android
  emulator). On a physical device, change this from Settings to your machine's
  LAN IP.
