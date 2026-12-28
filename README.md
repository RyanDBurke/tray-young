# <img src="internal/art/ball.png" alt="" width="32"> Tray Young

NBA scores and tip-off times, right from your Windows tray.

<img src="docs/popup.png" alt="The popup, with a tile for each of the day's games. The Lakers' live game is first, with a star. Below it are the other live games, with the score and clock, and then the finals. At the bottom are buttons for yesterday, today and tomorrow, and a gear." width="372">

## What it does

- The icon is an orange basketball.
- Hover over the icon to see every game today, with scores or tip-off times in your time zone. Click Yesterday or Tomorrow for theirs.
- Click the gear to pick up to three teams, and their games are always first and highlighted.
- It starts with Windows. To stop that, click the gear and turn off Start with Windows, or turn off tray-young in Windows under Settings > Apps > Startup.

Scores come from an unofficial ESPN feed, and can be about a minute old. It's for keeping loose track, not for following every play. ESPN could change the feed at any time, and then scores would stop until there's a new version of the app.

## Download

You need Windows 11. The app hasn't been tried on Windows 10. Get the zip for your PC's processor from the [latest release](https://github.com/RyanDBurke/tray-young/releases/latest):

| System type | Download |
| --- | --- |
| x64-based processor (most PCs) | `tray-young-x64.zip` |
| ARM-based processor (such as Snapdragon) | `tray-young-arm64.zip` |

To see which you have, open Settings > System > About and look for **System type**.

1. Right-click the zip, pick **Extract All**, and extract it to a folder where it can stay, such as `%LOCALAPPDATA%\Programs\TrayYoung`. The app starts with Windows from there.
2. Open `tray-young.exe`. There's no window, only the basketball in the tray.

To update, click the gear, then **Quit app**, and replace the files with the new ones.

### If Windows warns you

The app isn't signed, so Windows doesn't know who made it. If it says **Windows protected your PC**, click **More info**, then **Run anyway**. If Smart App Control is on, Windows may block the app without offering that.

To check that a download is the one published here, compare its SHA-256 with the one in the release's `SHA256SUMS.txt`:

```powershell
Get-FileHash .\tray-young-x64.zip
```

### If you can't see the icon

It should put itself next to the clock. If it's behind the **^** arrow instead, click the arrow and drag the basketball onto the taskbar. You can also turn it on under Settings > Personalization > Taskbar > Other system tray icons.

### Removing it

1. Click the gear, then **Quit app**.
2. Delete the folder you extracted it to.
3. To remove it from the apps that start with Windows, and delete its settings, run this in PowerShell:

```powershell
$windows = 'HKCU:\Software\Microsoft\Windows\CurrentVersion'
Remove-ItemProperty "$windows\Run" 'Tray Young' -ErrorAction Ignore
Remove-ItemProperty "$windows\Explorer\StartupApproved\Run" 'Tray Young' -ErrorAction Ignore
Remove-Item 'HKCU:\Software\TrayYoung' -Recurse -ErrorAction Ignore
```

## Build it

You need Windows and [Go](https://go.dev/dl/) (the version in `go.mod`). From the repo root, in PowerShell:

```powershell
.\build.ps1
```

This checks and tests the code, then builds `dist\x64\tray-young.exe` and `dist\arm64\tray-young.exe`. Use the one for your PC's processor. If Windows blocks the script, run `powershell -ExecutionPolicy Bypass -File .\build.ps1`.

The design and conventions are in [`docs/architecture.md`](docs/architecture.md).

## Disclaimer

Tray Young is an unofficial fan project. It isn't affiliated with or endorsed by the NBA, its teams or its players, or by ESPN.

## License

[MIT](LICENSE). The popup's font is [Barlow Condensed](https://github.com/jpt/barlow), under the [SIL Open Font License](internal/tray/font/OFL.txt).
