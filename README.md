# CeDe (non-ADB)

Send the current page or a link from Brave, Chrome, Edge or Chromium to Android TV. Pair with a code on the TV and click the toolbar button. YouTube video links go to the TV browser by default. Android chooses the handler for other links.

**[Download the desktop installer](https://github.com/Haedeskerbex/CeDe-non-ADB/releases/latest)** · [How the prototype performed](docs/experiments.md) · [Original CeDe](https://github.com/Haedeskerbex/CeDe)

This independent fork starts from CeDe v0.3.0. Both editions can coexist. This edition uses Android TV Remote Service v2. It requires a desktop helper for the local TLS connection. No ADB, TV developer options, Python, or extra TV app is required. Use original CeDe if you need to select a specific installed TV browser.

## Get started

1. Download the **CeDe-Remote** archive for your computer from Releases. Extract it. Run **CeDe-Remote-Setup.exe** on Windows or **CeDe-Remote-Setup.command** on Mac. On Linux x64, open a terminal in the extracted folder and run `./CeDe-Remote-Setup`. Installers are unsigned. Use only software you trust.
2. Open `brave://extensions`, `chrome://extensions` or `edge://extensions`. Enable browser **Developer mode** and choose **Load unpacked**. Select the extension folder printed by the installer. On Linux press Ctrl+L to paste the path, or Cmd+Shift+G on Mac.
3. Put both devices on the same trusted local network and turn on your TV. Select its address in setup or enter the private IPv4 address from TV network settings.
4. Choose **Show code on TV**. Enter all six characters from the **CeDe Remote** prompt, including letters. Choose **Pair and save**, then **Open example.org**.
5. Pin CeDe (non-ADB). Click it on a webpage, right-click a link or use **Alt+Shift+R**. Right-click the toolbar icon for settings.

**Upgrading from 0.1.x?** Run the new installer, then click Reload on CeDe (non-ADB) in your browser’s extensions page. This updates both the native helper and the extension. Keep the same installed folder to retain your paired TV.

## Video handoff

Click the toolbar icon or use **Alt+Shift+R** on a playing or paused video. CeDe reads the current position at that moment, rounded down to the second. The TV opens the link independently. Playback on the computer continues until you pause it. For the closest match, pause before sending.

| Player | What CeDe sends |
| --- | --- |
| YouTube watch pages and Shorts | A timed watch link with playlist context when available |
| Netflix watch pages | An experimental time parameter. Sign in to the same TV profile. Netflix may ignore the parameter or use its own progress |
| Vimeo and direct MP4, WebM, OGV or M4V links | A media time fragment |
| Atlantic and other sites | The original page and a local seek reminder when the time is readable |

**Time** means a timed link was sent. **Try** means Netflix may ignore it. **Page** means the URL was sent without adding a time. Hover over the icon for details. Right-click the toolbar icon and choose **Send directly to TV (original URL)** to skip playback detection and the redirect. Android may open the YouTube app in this mode. Right-clicking a link always sends the link unchanged.

The scripting permission works with activeTab when you send a page. CeDe reads HTML video playback state on that page and accessible same-origin frames. Some embedded players, ads and live streams have no usable playback time. It stores no watch history and sends no cookies, media source URLs extracted from players or signed-in session data. A timestamp is included in the destination URL for supported players. A TV app may ignore it or require you to press Play.

Run `node --test tests/resume.test.cjs` from the repository root for playback tests.

## Compatibility

Tested on Linux with a Sony BRAVIA VU1. Windows, macOS and other TV models are experimental. The TV needs Android TV Remote Service v2 with app links enabled and a handler for web URLs. Some devices may show an app chooser. The TV decides which app receives each link. A successful send indicates no immediate rejection. The protocol does not confirm page loads.

- **No TVs found** — Use the IP address directly. Guest networks, client isolation and VPNs can block discovery or pairing. The helper uses local mDNS and TCP 6467 for pairing and 6466 for control.
- **Connection failed** — Wake the TV, confirm the address, update Android TV Remote Service and try pairing again. If the address or TV key changes, reconnect through setup.
- **Helper unavailable** — Run the matching installer and reload this extension. The original CeDe helper is separate. Sandboxed browser packages can block native messaging.
- **Page needs a login** — Sign in on the TV. Desktop cookies and form state stay on the computer.

## How the YouTube redirect works

The helper checks the paired TV’s identity before starting a temporary HTTP listener on the laptop’s local interface. It sends the TV a random single-use URL. The TV browser requests that URL and receives an HTTP 302 response with an empty body and the timestamped YouTube destination. No waiting page or JavaScript redirect is involved. Brave on a Sony BRAVIA VU1 resumed a test video at 1:15. Other TV browsers may behave differently.

Only a GET from the paired TV address for the exact temporary URL can consume the redirect. The listener closes after delivery, launch failure or an 18-second timeout. If the TV cannot reach the laptop, check that both are on a trusted network without client isolation. Use the direct-send menu option if inbound connections are blocked.

## Privacy and removal

CeDe sends the selected HTTP or HTTPS address including queries and fragments directly to your TV. The YouTube redirect uses unencrypted HTTP on your local network, so the destination URL and playback time may be visible to observers on that network. Use a trusted network and avoid private links. No analytics or cloud relay. The extension stores one TV address, model and public key fingerprint locally. The helper saves a remote-control credential in remote.pem under the installation folder. Protect this key like a physical remote. The pairing code is used during setup only.

**Forget TV** deletes the helper’s shared pairing credential for this computer user, affecting all TVs and browser profiles using this edition. Remove the pairing on the TV too if supported. To uninstall, remove the extension in your browser and run the installer with `--remove`. Delete the installed folder at `~/.local/share/cede-remote` or `%LOCALAPPDATA%\\CeDeRemote`.

## Development

Use Go 1.23 or later. Run `go test ./...`, `go vet ./...` and `go build -o CeDe-Remote-Setup .`. The Go binary embeds the Manifest V3 extension and registers a separate native host, org.cede.remote. Pairing uses a persistent native messaging port. Subsequent sends check the TV public key against the pairing fingerprint. The [optional Python experiments](experiments/remote.py) are independent of the installer. See [test notes](docs/experiments.md) for reproduction instructions.

MIT licensed. Based on [Haedeskerbex/CeDe](https://github.com/Haedeskerbex/CeDe/tree/7c97f3e). Protocol reference and experiments used [androidtvremote2](https://github.com/tronikos/androidtvremote2).
