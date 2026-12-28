# <img src="internal/art/ball.png" alt="" width="32"> Tray Young

NBA scores and tip-off times, right from your Windows tray.

> **Not ready to use yet.** The first version is being built: see the [v0.1.0 milestone](https://github.com/RyanDBurke/tray-young/milestone/1).

## The plan

- The icon is an orange basketball.
- Hover over the icon to see every game today, with scores or tip-off times in your time zone. Click Yesterday or Tomorrow for theirs.
- Click the gear to pick up to three teams, and their games are always first and highlighted.
- It starts with Windows. To stop that, click the gear and turn off Start with Windows, or turn off tray-young in Windows under Settings > Apps > Startup.

Scores refresh about once a minute during games. It's for keeping loose track, not for following every play.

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
