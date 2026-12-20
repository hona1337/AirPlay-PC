# Changelog

This page tracks public releases of AirPlay PC. Dates use UTC.

## [1.0.0](https://github.com/hona1337/AirPlay-PC/releases/tag/1.0.0) — 2026-12-20

**Graphite Edition** is the first public release for Windows 10 and 11 (x64).

### Screen mirroring

- Mirror an iPhone screen with audio over AirPlay. Choose the receiver name and enter the PIN shown on the PC when prompted.
- Select 720p, 1080p, 1440p or 4K and a frame rate limit of 30, 60 or 120 FPS. Check the log to compare incoming and displayed frame rates.
- Mirror an Android device over USB from Android 5 onward. Android 11 and later also support audio forwarding and wireless debugging over Wi-Fi.
- Pair Android over Wi-Fi with a QR code or a six-digit pairing code. If automatic discovery fails, enter the connection address and port manually.
- Open Windows projection settings from the Miracast shortcut on compatible PCs.

### Desktop experience

- Run the portable app directly from the extracted folder and create a desktop shortcut.
- Switch between 14 interface languages without restarting. AirPlay PC remembers the selection.
- Press **F1** on the home or Wi-Fi screen for illustrated help, or open `Help.html` offline.

### Known limitations

- The iPhone chooses the actual stream resolution and frame rate. Low-latency playback can affect audio synchronization.
- Android mirroring is view-only. Use the phone to control apps.
- Protected video may appear black. Networks with device isolation can prevent wireless discovery.
