"""Optional hardware experiments. See docs/experiments.md before running."""
import argparse
import asyncio
import getpass
import ipaddress
import os
from pathlib import Path
from androidtvremote2 import AndroidTVRemote

async def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("tv", type=ipaddress.IPv4Address)
    parser.add_argument("test", choices=["pair", "link", "browser", "keyboard", "focus"])
    args = parser.parse_args()
    if not args.tv.is_private or args.tv.is_loopback or args.tv.is_unspecified:
        parser.error("Use your TV's LAN IPv4 address")
    os.umask(0o077)
    folder = Path.home() / ".cede-experiment"
    folder.mkdir(mode=0o700, exist_ok=True)
    tv = AndroidTVRemote("CeDe experiment", str(folder / "test.crt"),
                         str(folder / "test.key"), str(args.tv))
    await tv.async_generate_cert_if_missing()
    try:
        if args.test == "pair":
            await tv.async_start_pairing()
            code = await asyncio.to_thread(getpass.getpass, "TV code: ")
            await tv.async_finish_pairing(code.strip())
        await asyncio.wait_for(tv.async_connect(), 12)
        await asyncio.sleep(2)
        print("Before", tv.current_app)
        browser = "com.internet.tvbrowser"
        if args.test == "browser":
            tv.send_launch_app_command(browser)
        elif args.test == "link":
            tv.send_launch_app_command("https://example.org/?cede=remote")
        elif args.test in ("keyboard", "focus"):
            if tv.current_app != browser:
                raise SystemExit("Open BROWSER first.")
            if args.test == "focus":
                tv.send_key_command("F6")
            else:
                answer = await asyncio.to_thread(input, "Empty address bar focused? [y/N] ")
                if answer.lower() == "y" and tv.current_app == browser:
                    tv.send_text("https://example.org/?cede=keyboard")
                    await asyncio.sleep(1)
                    if tv.current_app == browser:
                        tv.send_key_command("ENTER")
        await asyncio.sleep(5)
        print("After", tv.current_app)
    finally:
        tv.disconnect()

if __name__ == "__main__":
    asyncio.run(main())
