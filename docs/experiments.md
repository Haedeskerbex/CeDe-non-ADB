# Android TV Remote v2 handoff experiments

Test hardware was a Sony BRAVIA VU1 with Brave and BROWSER installed. The initial experiments used [androidtvremote2](https://github.com/tronikos/androidtvremote2). The released helper implements pairing and app links directly in Go.

| Test | Result on this TV |
| --- | --- |
| Pair with the TV code | Worked without debugging |
| Send an ordinary HTTPS link from Home | Opened Brave |
| Launch com.internet.tvbrowser by package or targeted intent | Remote service rejected both |
| Send the Explorer key | Opened Brave |
| Menu, F6 or Ctrl+L in BROWSER | No confirmed address focus |
| Manually focus an empty address bar in BROWSER, send URL then Enter | Example Domain loaded |
| Go helper discovery, pairing and a second process sending a link | Worked. Enable the power status feature during negotiation to receive RemoteStart on this set |

The launcher layout varies by user. CeDe never navigates a fixed number of tiles, sends keys to an unknown field or attempts to override the TV’s choice of handler.

## Optional reproduction

In a disposable Python environment, install `androidtvremote2==0.3.3`. Run `python experiments/remote.py TV_IP pair` on your trusted network. Replace TV_IP with your TV’s address. Repeat with `link`, `browser`, `focus` or `keyboard` instead of `pair`. The keyboard test requires a manually focused empty address bar in BROWSER. Confirm visually before pressing y. Only a public example URL is sent. These tests use a separate pairing identity in ~/.cede-experiment. Delete that folder after testing and remove the pairing on the TV if supported.
