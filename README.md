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

<h3 align="center">Live NBA scores and tip-off times, right from your Windows tray.</h3>

<p align="center">
  <img src="docs/showcase.gif" width="800" alt="A right-click on the basketball in the Windows tray opens a menu of all 30 teams, where the Dallas Mavericks and the Denver Nuggets are picked and get a star. Then the popup shows today's games, with those two teams' live games on top. A click on Yesterday shows the final scores, and one on Tomorrow shows the tip-off times. It ends with the basketball, the name Tray Young and the tagline.">
</p>

## Table of contents

- [What it does](#what-it-does)
- [Download](#download)
- [Uninstall](#uninstall)
- [Developers](#developers)
- [License](#license)

---

## What it does

- **HOVER** over the basketball <img src="internal/art/ball.png" width="20" alt="(the app's icon)"> to see live scores and tip-off times
- **FAVORITE** your top teams

## Download

[![Latest release](https://img.shields.io/github/v/release/RyanDBurke/tray-young?label=latest%20release)](https://github.com/RyanDBurke/tray-young/releases/latest)

1. **DOWNLOAD** the `tray-young-x64.zip` or `tray-young-arm64.zip`
2. **EXTRACT** the zipped folder
3. **DOUBLE-CLICK** `tray-young.exe` and follow the installation window

> [!WARNING]
> If Windows warns you that the app isn't signed yet. Click `More info`, then `Run anyway`

## Uninstall

**OPEN** your Windows settings

```text
Settings
└── Apps
    └── Installed apps
        └── Tray Young → Uninstall
```

## Developers

1. **REQUIREMENTS** [Golang](https://go.dev/dl/)
2. **THEN** run this in PowerShell from the repo's root

   ```powershell
   powershell -ExecutionPolicy Bypass -File .\build.ps1
   ```

> [!NOTE]
> Design conventions are in [`docs/architecture.md`](docs/architecture.md)

## License

[MIT](LICENSE)

The popup's font is [Barlow Condensed](https://github.com/jpt/barlow), under the [SIL Open Font License](internal/tray/font/OFL.txt). Tray Young is an unofficial fan project. It isn't affiliated with or endorsed by the NBA, its teams or its players, or by ESPN.
