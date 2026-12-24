# ABAEV — Android network optimizer (starter 0.1.0)

This repository is a real Android Studio starter project plus a separate Go diagnostics service.

## Included
- Kotlin / Jetpack Compose dark premium UI.
- Wi-Fi / cellular transport detection using Android ConnectivityManager.
- DNS lookup timing and TCP connection timing.
- TCP_NODELAY on the app's own diagnostic socket.
- Operator profile selector (currently UI-only; it does not change carrier infrastructure).
- Separate Go HTTP diagnostic engine (`/health`, `/tcp-check`).

## Build Android app
1. Open this folder in Android Studio (Giraffe or newer).
2. Install Android SDK 35 and JDK 17.
3. Let Gradle sync.
4. Run `app` on a real Android phone.

## Run Go diagnostics engine
```bash
cd engine
go run . -listen 127.0.0.1:8787
```
Then visit `http://127.0.0.1:8787/health` on the same host.

## Important engineering limits
- A normal Android app cannot increase modem transmit power, change tower scheduling, or force an operator to use a faster route.
- Without root, VPNService, or privileged carrier APIs, it cannot transparently optimize traffic belonging to every other app.
- This starter does not silently change Android Private DNS. A later settings flow can guide the user to Android's supported Private DNS settings.
- DNS and TCP timings are diagnostics, not a speed test. Reliable throughput tests need a controlled test endpoint and user consent to consume data.
- The operator menu is a profile selector placeholder; carrier-specific optimization requires verified APN/carrier settings and must not overwrite them automatically.
- The Go engine is currently standalone. Integrating it into Android requires gomobile/NDK packaging and a defined local IPC boundary. It is not a VPN, proxy, or tunnel.

## Next implementation milestones
1. Add a `NetworkCallback` live monitor and per-network measurements.
2. Add a user-approved Private DNS settings helper (no silent system modification).
3. Add a controlled throughput test endpoint and data-usage warning.
4. Add per-network binding for ABAEV-owned sockets.
5. Package Go as an Android library only after defining the API and device ABI targets.
6. Add robust tests, crash handling, privacy disclosure, and release signing.
