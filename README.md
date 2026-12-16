# CeDe (non-ADB)

Send the current page or a link from Brave, Chrome, Edge or Chromium to Android TV. Pair with a code on the TV and click the toolbar button. Android chooses the default browser or another app associated with the link.

**[Download the desktop installer](https://github.com/Haedeskerbex/CeDe-non-ADB/releases/latest)** · [How the prototype performed](docs/experiments.md) · [Original CeDe](https://github.com/Haedeskerbex/CeDe)

This independent fork starts from CeDe v0.3.0. Both editions can coexist. This edition uses Android TV Remote Service v2. It requires a desktop helper for the local TLS connection. No ADB, TV developer options, Python, or extra TV app is required. Use original CeDe if you need to select a specific installed TV browser.

## Get started

1. Download the **CeDe-Remote** archive for your computer from Releases. Extract it. Run **CeDe-Remote-Setup.exe** on Windows or **CeDe-Remote-Setup.command** on Mac. On Linux x64, open a terminal in the extracted folder and run `./CeDe-Remote-Setup`. Installers are unsigned. Use only software you trust.
2. Open `brave://extensions`, `chrome://extensions` or `edge://extensions`. Enable browser **Developer mode** and choose **Load unpacked**. Select the extension folder printed by the installer. On Linux press Ctrl+L to paste the path, or Cmd+Shift+G on Mac.
3. Put both devices on the same trusted local network and turn on your TV. Select its address in setup or enter the private IPv4 address from TV network settings.
4. Choose **Show code on TV**. Enter all six characters from the **CeDe Remote** prompt, including letters. Choose **Pair and save**, then **Open example.org**.
5. Pin CeDe (non-ADB). Click it on a webpage, right-click a link or use **Alt+Shift+R**. Right-click the toolbar icon for settings.

## Compatibility

Tested on Linux with a Sony BRAVIA VU1. Windows, macOS and other TV models are experimental. The TV needs Android TV Remote Service v2 with app links enabled and a handler for web URLs. Some devices may show an app chooser. The TV decides which app receives each link. A successful send indicates no immediate rejection. The protocol does not confirm page loads.

- **No TVs found** — Use the IP address directly. Guest networks, client isolation and VPNs can block discovery or pairing. The helper uses local mDNS and TCP 6467 for pairing and 6466 for control.
- **Connection failed** — Wake the TV, confirm the address, update Android TV Remote Service and try pairing again. If the address or TV key changes, reconnect through setup.
- **Helper unavailable** — Run the matching installer and reload this extension. The original CeDe helper is separate. Sandboxed browser packages can block native messaging.
- **Page needs a login** — Sign in on the TV. Desktop cookies, playback position and form state stay on the computer.

## Privacy and removal

CeDe sends the selected HTTP or HTTPS address including queries and fragments directly to your TV. Avoid private links. No analytics or cloud relay. The extension stores one TV address, model and public key fingerprint locally. The helper saves a remote-control credential in remote.pem under the installation folder. Protect this key like a physical remote. The pairing code is used during setup only.

**Forget TV** deletes the helper’s shared pairing credential for this computer user, affecting all TVs and browser profiles using this edition. Remove the pairing on the TV too if supported. To uninstall, remove the extension in your browser and run the installer with `--remove`. Delete the installed folder at `~/.local/share/cede-remote` or `%LOCALAPPDATA%\\CeDeRemote`.

## Development

Use Go 1.23 or later. Run `go test ./...`, `go vet ./...` and `go build -o CeDe-Remote-Setup .`. The Go binary embeds the Manifest V3 extension and registers a separate native host, org.cede.remote. Pairing uses a persistent native messaging port. Subsequent sends check the TV public key against the pairing fingerprint. The [optional Python experiments](experiments/remote.py) are independent of the installer. See [test notes](docs/experiments.md) for reproduction instructions.

MIT licensed. Based on [Haedeskerbex/CeDe](https://github.com/Haedeskerbex/CeDe/tree/7c97f3e). Protocol reference and experiments used [androidtvremote2](https://github.com/tronikos/androidtvremote2).
