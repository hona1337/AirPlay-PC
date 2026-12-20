<p align="center">
  <img src="Banner.png" width="100%" alt="AirPlay PC — Graphite Edition">
</p>

<p align="center"><strong>Mirror your iPhone or Android screen on Windows 10 and 11.</strong><br>
Use AirPlay for iPhone, or connect Android over Wi-Fi or USB.</p>

<p align="center">
  <a href="https://github.com/hona1337/AirPlay-PC/releases/download/1.0.0/AirPlay-PC-1.0.0-Graphite-Windows-x64.zip"><img src="Download.svg" width="324" alt="Download AirPlay PC 1.0.0 for Windows x64"></a>
</p>

<p align="center">
  <a href="https://github.com/hona1337/AirPlay-PC/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/hona1337/AirPlay-PC?style=flat-square&amp;labelColor=272b30&amp;color=b6eadc"></a>
  <a href="https://github.com/hona1337/AirPlay-PC/releases"><img alt="Total release downloads" src="https://img.shields.io/github/downloads/hona1337/AirPlay-PC/total?style=flat-square&amp;labelColor=272b30&amp;color=b6eadc"></a>
  <a href="https://github.com/hona1337/AirPlay-PC/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/hona1337/AirPlay-PC?style=flat-square&amp;label=stars&amp;labelColor=272b30&amp;color=b6eadc"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> · <a href="#connect-your-phone">Connect your phone</a> · <a href="#troubleshooting">Troubleshooting</a> · <a href="https://github.com/hona1337/AirPlay-PC/releases">All releases</a>
</p>

## Quick start

1. Download the [Windows x64 ZIP](https://github.com/hona1337/AirPlay-PC/releases/download/1.0.0/AirPlay-PC-1.0.0-Graphite-Windows-x64.zip) and extract the entire archive. The **Code → Download ZIP** menu gives you the source code.
2. Open **AirPlay-PC.exe**. Keep the `runtime` folder beside it. No installer is required.
3. The app opens in Russian on first launch. Select **English** from the language menu next to the help button. Your choice is saved automatically.

<p align="center">
  <img src="Graphite.png" width="820" alt="English interface preview with AirPlay quality and FPS controls, receiver name, and Android connection options">
  <br><em>Graphite Edition · English interface preview</em>
</p>

## Connect your phone

| Device | Connection | What you need |
| --- | --- | --- |
| iPhone | AirPlay with audio | Phone and PC on the same local network |
| Android 11 or later | Wi-Fi | Wireless debugging and QR or manual pairing |
| Android 5 or later | USB | USB debugging and a data cable |
| Miracast devices | Wireless display | A compatible PC with wireless projection enabled |

### iPhone via AirPlay

1. Connect your iPhone and PC to the same router. The PC can use Ethernet.
2. Choose **Quality** and **FPS**, then click **Start receiver**.
3. Open **Control Center → Screen Mirroring** on your iPhone and choose the receiver name shown on your PC.
4. Enter the PIN displayed on the PC if prompted. Click **Stop** to end the session.

AirPlay quality options range from 720p to 4K. The 30, 60 and 120 FPS settings are limits. Your iPhone chooses the actual stream resolution and frame rate. Open **Log** to compare incoming frames with video output.

### Android over Wi-Fi

1. Connect both devices to the same local network. On your phone, enable **Developer options → Wireless debugging**.
2. On the PC, choose **Via Wi-Fi → Connect via QR code**.
3. On the phone, open **Wireless debugging → Pair device with QR code** and scan the PC screen within two minutes. The app will try to start mirroring automatically.

<details>
<summary><strong>Pair manually or reconnect an existing device</strong></summary>

For first-time pairing, tap **Pair device with pairing code** on the phone. Enter the IP address, pairing port and six-digit code in the PC pairing form. Click **Pair devices**.

To start mirroring, return to the main **Wireless debugging** screen on the phone. Enter the IP address and connection port shown there, then click **Start mirroring**. The connection port usually differs from the pairing port. If the devices are already paired, go straight to this step.

</details>

### Android over USB

Enable **USB debugging**, unlock your phone and connect a USB data cable. Select **Via USB** and approve the request on the phone. Close the video window to disconnect.

Android mirroring is view-only. Audio forwarding requires Android 11 or later. Only authorize a trusted PC and turn off debugging after use.

### Miracast

The **Miracast** button opens Windows projection settings. If prompted, install the **Wireless Display** optional feature and launch it. Use **Cast** or **Smart View** on a compatible phone to select your PC.

## Troubleshooting

| Problem | What to try |
| --- | --- |
| The iPhone cannot find the PC | Start the receiver and check that the network allows communication between devices. Guest networks may block discovery. |
| The QR code expires | Generate a new code or use manual pairing. Scan from Wireless debugging on the phone. |
| Video lags or audio drifts | Stop the receiver, try 720p at 30 FPS and reconnect. Low-latency playback can affect audio sync. |
| One app shows a black screen | Test a personal video. Some protected content blocks mirroring. |

Press **F1** on the home or Wi-Fi screen for illustrated help. Press **Esc** to return. You can also open `Help.html` from the extracted folder without an internet connection.

The interface and offline guide support **14 languages** including English, Russian, Kazakh, Simplified Chinese, Spanish, German, French, Arabic, Japanese, Korean, Turkish, Brazilian Portuguese, Uzbek and Persian.

## Build and contribute

The [Windows interface](source/frontend) uses Go and Win32. The [build guide](source/BUILD.md) covers the frontend, UxPlay patches, FFmpeg and runtime packaging. Android mirroring uses scrcpy and ADB.

[Report a bug](https://github.com/hona1337/AirPlay-PC/issues) with your Windows version, phone model and connection method. Remove pairing codes, IP addresses and private notifications before sharing logs or screenshots. For sensitive issues, follow the [security reporting policy](SECURITY.md).

## License and credits

AirPlay PC is distributed under the [GNU General Public License v3.0](licenses/UxPlay-GPL-3.0.txt). The application code was generated with AI. UxPlay, FFmpeg, scrcpy and other dependencies retain their [respective licenses](licenses/THIRD-PARTY.txt).

Created by [@hona1337](https://github.com/hona1337) in Kazakhstan. This independent project is not affiliated with Apple Inc. AirPlay is a trademark of Apple Inc.
