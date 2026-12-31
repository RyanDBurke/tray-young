<p align="center">
  <img src="internal/art/ball.png" width="160" alt="Tray Young's icon, an orange basketball">
</p>

<h1 align="center">Tray Young</h1>

<p align="center">
  <img src="https://img.shields.io/github/downloads-pre/RyanDBurke/tray-young/total">
  <a href="https://github.com/RyanDBurke/tray-young/releases"><img src="https://img.shields.io/github/v/release/RyanDBurke/tray-young?include_prereleases" alt="Latest release"></a>
  <br>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/RyanDBurke/tray-young" alt="License: MIT"></a>
  <a href="https://github.com/RyanDBurke/tray-young/actions/workflows/ci.yml"><img src="https://github.com/RyanDBurke/tray-young/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2011%20(x64%20%7C%20ARM64)-0078D6" alt="Platform: Windows 11 (x64 | ARM64)">
</p>

<h3 align="center">NBA scores and tip-off times, right from your Windows tray.</h3>

<p align="center">
  <img src="docs/showcase.gif" width="800" alt="A right-click on the basketball in the Windows tray opens a menu of all 30 teams, where the Dallas Mavericks are picked and get a star. Then the popup shows today's games, with the Mavericks' live game on top. A click on Yesterday shows the final scores, and one on Tomorrow shows the tip-off times. It ends with the basketball, the name Tray Young and the tagline.">
</p>

## Table of contents

- [What it does](#what-it-does)
- [Download](#download)
- [Uninstall](#uninstall)
- [Build it](#build-it)
- [License](#license)

---

## What it does

- **Hover** over the basketball to see today's games, with scores or tip-off times in your time zone. Yesterday's and tomorrow's are a click away.
- **Click the gear** to pick up to three teams. Their games come first, with a star.
- **Make it bigger or smaller** with the gear too. Under Size, each basketball is a size.
- **It tells you when there's an update.** The gear gets an orange dot. Once a day the app asks GitHub for the latest version, and sends nothing about you.
- **It starts with Windows.** You can turn that off with the gear, or in Windows under Settings > Apps > Startup, where it's called tray-young.

Scores come from an unofficial ESPN feed that could change at any time, and can be about a minute old.

## Download

You need Windows 11. It hasn't been tried on Windows 10.

1. Get the zip for your PC from the [latest release](https://github.com/RyanDBurke/tray-young/releases/latest). Settings > System > About shows your **System type**:
   - **x64-based processor** (most PCs): `tray-young-x64.zip`
   - **ARM-based processor** (such as Snapdragon): `tray-young-arm64.zip`
2. Right-click the zip and choose **Extract All**, then open `tray-young.exe` in the new folder.
3. Choose **Install**, and pick your favorite teams if you like.

It installs for your account only, so it doesn't need an administrator. It's in the Start menu too, and you can delete the zip and the folder.

**If Windows warns you:** the app isn't signed, so Windows may say it protected your PC. Click **More info**, then **Run anyway**. Smart App Control, if it's on, may block the app without offering that. Each release has a `SHA256SUMS.txt` to check your download against.

**If you can't see the icon:** click the **^** arrow by the clock, and drag the basketball onto the taskbar.

**To update:** when the gear has an orange dot, click it, then **Update available**, and choose **Update**. Your teams and settings are kept. You can also get the new zip and open it as above.

**If you have version 0.1.0,** it can't tell you about updates, so get the new zip. You can delete the folder you had it in afterwards.

## Uninstall

Open **Settings > Apps > Installed apps**, find **Tray Young**, and choose **Uninstall**. It asks first. Then it closes the app and removes it, with its settings.

Don't just delete the folder, or Tray Young stays in that list with an Uninstall button that doesn't work.

**If it isn't in the list,** open the app once. Version 0.1.0 never adds itself, so [update it](#download) first.

## Build it

With [Go](https://go.dev/dl/) installed, run this in PowerShell from the repo's root:

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

It checks and tests the code, then builds `dist\x64\tray-young.exe` and `dist\arm64\tray-young.exe`. The design and conventions are in [`docs/architecture.md`](docs/architecture.md).

## License

[MIT](LICENSE). The popup's font is [Barlow Condensed](https://github.com/jpt/barlow), under the [SIL Open Font License](internal/tray/font/OFL.txt).

Tray Young is an unofficial fan project. It isn't affiliated with or endorsed by the NBA, its teams or its players, or by ESPN.
