# Architecture and conventions

How Tray Young is designed and the rules its code follows. Read this before writing code. When a decision is made or changed, update this file in the same change.

Numbers like #5 are [GitHub issues](https://github.com/RyanDBurke/tray-young/issues). **Parts marked with an open issue are planned, not built**, and that issue may change them.

## Overview

One Windows program, `tray-young.exe`, with no main window, only a few screens for installing and uninstalling it:

```
ESPN scoreboard ──▶ espn ──▶ games ──▶ refresh ──▶ tray ──▶ icon + popup
                    fetch    which day  when to     draw
                    + parse  is today   fetch next

GitHub releases ──▶ update ──▶ tray ──▶ the menu's update button
```

## Decisions

- **Go**, over C#. C# suits Windows apps with rich screens, but this one only draws a small popup. Go makes one small exe with no runtime to install. Reconsider if the popup ever needs scrolling, animation or many controls.
- **Tray Young is its own app.** Its tray icon code started as a copy of what [Blip](https://github.com/RyanDBurke/blip) had (#5), but the popup is new, in code and design (#6). Don't copy more from Blip.
- **Scores are roughly current, not live.** One request a minute during games is enough, and almost none are needed otherwise (#4).
- **ESPN's scoreboard feed** (#2). It needs no API key and has the teams, scores, clock, tip-off times and team colors. It's unofficial and can change without notice, so only the `espn` package knows its format.
- **The day changes at 3 AM Eastern** (#3), for every user, because West Coast games run past midnight Eastern.
- **The popup shows one day at a time** (#19): yesterday, today or tomorrow. It always opens on today, even in the morning, so seeing last night's scores takes a click.
- **The icon is always the orange basketball** (#15). It used to be a gray outline when no game was on (#5), but one look is simpler and easier to recognize. A dot for live games would cover much of a 16-pixel icon, and resting the mouse on it already shows what's on.
- **The app draws its own popup** (#6). Windows' hover text holds 127 characters, too few for a busy night. That text is still set, as a short summary for screen readers and as the fallback. It has a look of its own, a scoreboard of tiles (#15).
- **The app draws its own menu** (#20). Windows' menus close after every pick, so choosing three teams took three trips, and they can't look like the popup. The cost is that screen readers can't read it, which was accepted.
- **The exe is its own installer** (#47). Opened anywhere else, it copies itself to its folder. A separate installer would be a second program to build, or another tool to depend on, and the exe alone only put a small icon by the clock, so it was hard to tell that it had worked.
- **The 30 teams and their colors are built in** (#8), in `games.Teams`. The menu needs them without a connection, and a test checks that each color can be read. ESPN's own colors change now and then.
- **It's for Windows 11.** It has never been tried on Windows 10, and the README's badge only names Windows 11 (#9).
- **Every build and release covers x64 and ARM64.** Go builds both from any PC. ARM64 is tested by hand on an ARM64 PC, since CI's tests run on x64.
- **No NBA or team logos**, and no player's name or picture. The name is a pun, and the README says the app is unofficial.

## Layout

```
tray-young/
├── cmd/tray-young/      the program; main.go stays thin
├── internal/            everything else
│   ├── espn/            fetch and parse the scoreboard (#2)
│   ├── games/           the Game type, which games are today's (#3), their order (#6),
│   │                    the 30 teams and their colors (#8)
│   ├── refresh/         when to fetch next; keeps the last good scores (#4)
│   ├── art/             the basketball and star drawings, at any size
│   ├── tray/            icon (#5), popup (#6, #15, #19), menu (#8, #20), screens (#47)
│   │   └── font/        the popup's font and its license (#15)
│   ├── settings/        what the user has chosen: their teams (#8), the size (#40)
│   ├── startup/         starting with Windows (#27)
│   ├── install/         opening the exe: installing, updating, or showing it's running (#47)
│   ├── update/          finding and downloading a newer release (#51)
│   ├── uninstall/       the entry in Installed apps, and removing the app (#38)
│   └── win/             Windows API calls missing from x/sys/windows
├── tools/appicon/       developer tool: makes the exe's icon (#5)
├── docs/
├── build.ps1            local checks and build
└── .github/workflows/   the same checks for every pull request, and releases (#9)
```

- **A package is a responsibility, not a file type.** No `util`, `common`, `helpers` or `models`. Create a package when its issue needs it, and merge it back if it ends up tiny.
- **`games`, `update` and `win` import nothing from this module.** `espn` imports `games` for its types. `tray` never imports `espn` or `update`; `main` connects them.
- Sample files for tests go in `testdata/` next to the code that uses them.

## Network

- **The app contacts two things**: ESPN's scoreboard, and GitHub for newer releases (#51). Requests carry nothing about the user, including their teams and the version they have. The browser opens the website, not the app.
- Every request has a timeout, and none runs on the tray's thread.
- Treat every response as untrusted: a missing or odd field must never crash the app (#2).

### ESPN's feed

What `internal/espn` relies on, learned from real responses since there's no documentation:

- `?dates=YYYYMMDD` gives one day's games. The date is Eastern, so a 10:30 PM game in Los Angeles is on the date it is in New York. A busy night is about 20 KB compressed.
- An empty `events` list means no games. A missing one is an error, so a changed feed never looks like a day off.
- `status.type.state` is `pre`, `in` or `post`. **A postponed game is `post` with a score of 0-0**, like a final, but `completed` is false.
- The clock of a finished game can say 12:00, so `Clock` is only set while a game is live.
- Halftime is `in` with the name `STATUS_HALFTIME`. Overtime is period 5 and up.
- Six abbreviations differ from the usual ones: GS, NO, NY, SA, UTAH and WSH. `espn` changes them, so the rest of the app only sees GSW, NOP, NYK, SAS, UTA and WAS.
- **Networks** are in `broadcasts`, each with a `market` and `names`. A national one has the market `national`. League Pass is listed as `NBA League Pass` under `away`, and only from some days before the game. Anything odd there means no network, never a missing game.
- A game that can't be read is left out and counted, and the rest are still shown. The popup says how many are missing. If none can be read, that's an error.
- Redirects aren't followed, so the app can't be sent to another site.
- **Each request makes its own connection.** One can die silently while the computer sleeps, and over HTTP/2, which the feed uses, Go can keep trying to use it.

### When it refreshes

`internal/refresh` decides (#4). It gets games through its `Source` interface, so it doesn't import `espn`; `main` connects the two.

The three days are fetched separately, one request at a time and today's first. Each has its own failures, so one that can't be fetched doesn't hold up the others (#19).

- **Today, every minute** from the first tip-off until every game is over. Postponed and canceled games count as over, since they never become final. The few gaps between games aren't worth a special rule.
- **Today, otherwise,** at the next tip-off or after an hour, whichever is first. The hourly check is for schedule changes.
- **Yesterday** until every game is over, since the computer may have slept through the end of them. That's every minute before today's first tip-off, and every hour after it, in case the feed never finishes a game.
- **Tomorrow** every 6 hours. It's only for display, and rarely changes.
- **At the 3 AM change** each list moves along a day, and they're all fetched again, except yesterday's if it's over. Tomorrow's list is shown as today's until the new one arrives.
- **After a failure** it waits 1, 2, 4, 8, then 15 minutes, and keeps the last scores with the time they're from. The day changing ends the wait.
- **A day that isn't known** has `Known` false, which mustn't be shown as a day with no games. It's still loading if there's no error either (`Day.Loading`).
- **After sleep** it needs no signal from Windows. Go's timers count the time asleep, so a refresh that came due fires on waking.

### Updates

`internal/update` finds and downloads newer releases (#51). Only the installed copy looks for them, so a build that's being tried with `--run` doesn't.

- **It asks GitHub's API for the latest release** when the app starts, and then once a day. That one is never a prerelease or a draft. After a failure it waits 1, 2, 4, 8, then 15 minutes, then an hour each time, and the user isn't told. One address can ask 60 times an hour, which people on the same network share.
- **The answer has each zip's size and SHA-256**, so `SHA256SUMS.txt` isn't needed. Fetching that every day would also count as a download.
- **Nothing is unpacked before the size and the checksum match.** Then only the exe is, to a temp folder of its own. The checksum catches a damaged download, but not a hijacked GitHub account, since both come from there.
- **Downloads are only followed to `githubusercontent.com`**, which is where GitHub sends them.
- **The new exe is opened like the user would**, so it shows the Update screen (see Installing), and nothing is installed until the user chooses Update. Windows doesn't warn about it, because a file that the app saves has no mark for downloads. An antivirus or Smart App Control may still block it.
- **Old downloads are deleted** when the app starts, before the next download and when uninstalling. One that's still open stays until the next time.
- **A version without this can't tell its users about a newer one**, such as 0.1.0.

## Time

- Store times in UTC. Convert to Eastern only to work out the game day, and to local time only to show it.
- `games.Day` is the only place that decides which date is today's. It compares the hour on the clock in New York, so it's right on the nights the clocks change.
- "First tip-off" is the scheduled time, or a game being live or final if that comes first. Postponed and canceled games don't count, nor do ones without a time yet.
- `games` imports `time/tzdata`, because Windows doesn't include the time zone data Go needs. It adds about 400 KB to the exe.
- **Don't use `time.Local`.** Go reads the computer's time zone once, at startup, and the app can run for weeks. `win.LocalZone` asks Windows each time. `win.Uses24Hour` does the same for the 12 or 24-hour format.
- Logic that depends on the time takes it as an argument instead of calling `time.Now()`, so tests can set it. A loop that has to wait is tested with `testing/synctest`, which fakes the time.

## Windows

- Use `golang.org/x/sys/windows` when it has the function. Otherwise declare it in `internal/win`, loading the DLL with `windows.NewLazySystemDLL` (System32 only).
- Wrap each raw call in a small typed function that returns a Go `error`. Raw `uintptr` calls stay in `internal/win`.
- All window and tray work happens on one OS thread, locked with `runtime.LockOSThread()`. Other goroutines send work to it.

## The tray icon

- **`internal/art` has the only pictures**, both the maintainer's own drawings: `ball.png`, with a white outline added for dark taskbars, which the menu's sizes also use (#40), and `star.png`, for the popup. The app shrinks them to the exact size needed. The README shows the same ball.
- **The exe's icon** is in `cmd/tray-young/rsrc_windows_*.syso`, which `go build` links in by itself. After changing the drawing, remake them with the two commands at the top of `tools/appicon/main.go`; a test fails until you do. They run `go-winres` by version, so it isn't in `go.mod`.
- **The size is checked at every update**, and when Windows says a setting, the display or the scaling changed. The picture is only drawn again if it did.
- **Explorer restarting** empties the tray. It then broadcasts `TaskbarCreated`, and the icon is added again. Only top-level windows get that, so the hidden window is one.
- **The icon is pinned outside the `^` overflow area once**, by setting `IsPromoted` where Windows records the icon (`HKCU\Control Panel\NotifyIconSettings`). That's undocumented, so if it stops working the icon just starts in the overflow. The pinned exe's path is kept in `HKCU\Software\TrayYoung`, so a user's later choice sticks, and an exe that has moved, which Windows takes for a new one, is pinned again.
- **The first text is the app's name.** Windows gives screen readers an icon's first text and its current one together, as in "Tray Young 2 live, 1 final".
- **Its text starts with today's games of the user's teams**: "LAL 88, PHX 91, Q3 4:44. 2 live, 1 final". Windows allows 127 characters, so teams are abbreviated, and games that don't fit are left out.
- **One copy at a time**, by the mutex `Local\TrayYoung`. A second one that's started as the app exits without a word. Opened by the user, it isn't the app but a screen, which says that it's running (see Installing).

## The popup

`internal/tray` has it in parts: `tiles.go` decides what it says, `place.go` its size and position, `draw.go` draws it with `shapes.go` and `fonts.go`, and `popup.go` is the window. Only `popup.go` and the drawing call Windows.

- **Each game is a tile**, in two columns, with the teams stacked. A **live** one is filled and has the clearest outline, in the color of the text (#29). An **upcoming** one has a plainer outline. **Final**, postponed and canceled ones have a fainter outline, so that a day of finished games looks like the others. The fill and that outline always mean live, whoever is playing. The words differ too, so it doesn't depend on color.
- **The leading or winning team** has an arrow, and the other's score is dimmed. A tie has neither.
- **The network** is only on live and upcoming games: the national one, or else "League Pass". It's always dimmed. If two don't fit, the first is shown.
- **Order:** the games of the user's teams, then the rest. Both parts have live, upcoming, final, postponed, then canceled games, each by tip-off (`games.Sorted`). It's the same on every day. What's wrong, such as old scores, is said above them, all on one line.
- **Team colors:** each abbreviation is on its team's color, in white, or in black on a light color. A thin line around it makes the black ones show on a dark popup. The colors are the only sign of the teams besides the letters: no logos. A team that isn't one of the 30 is plain text.
- **A game of the user's teams** has a star, and comes first. It used to have a thick border too, but that made upcoming games look live (#29). The star is yellow, so it has a dark outline in light mode. Its tile is a whole row. Where that leaves too little room, which is on nights with 14 or 15 games on a 1080p screen at 200% or a 1440p one at 250%, or at the biggest sizes (#40), these games are in the two columns like the rest.
- **The day selector** (#19) is at the popup's edge nearest the taskbar or the icon, so usually at the bottom. A click picks a day. The days and the gear are buttons like the menu's, with a space between them (#51).
- **The gear** (#24) is at the right end of the same bar, since there's no room for another row. It opens the menu in the popup's place. Otherwise only a right-click on the icon does, which nobody is told about. It has an orange dot when there's an update (#51), the same as the menu's button for it.
- **The selector never moves.** When the popup opens, `place` finds room for a full day, which is 15 games in 9 rows and a line about what's wrong. A shorter list leaves the far end of that empty. The width is fixed, and the icon's place is only looked up when the popup opens.
- **It has to fit on the screen.** A full day needs 526 pixels at 100% scaling, or 476 with 8 rows, which is exactly what a 1080p screen has at 200%. So nothing can be made higher without making something else lower. If there's still no room, the list ends in "+N more", so the selector is always on the screen.
- **The font is Barlow Condensed**, built into the exe and given to Windows for this program only. Its digits aren't all as wide, so scores are written one digit at a time, or they'd move as they change. It has no arrow, so that's drawn.
- **Windows writes the text, and Go draws the shapes**, right into the picture's pixels. Windows' older drawing functions can't make smooth edges, and the newer ones would be a second library to call.
- **Opening:** without `NIF_SHOWTIP`, Windows sends `NIN_POPUPOPEN` when the mouse rests on the icon or the keyboard reaches it, instead of showing its hover text. The popup doesn't take the focus when it opens or a day is clicked, so the overflow area stays open too, and the user can keep typing in another app. Only a click on the gear gives it the focus (#28), since Windows then lets it pass that on to the menu. Otherwise it refuses, if the user has just typed in another app.
- **Closing:** a timer that only runs while the popup is open closes it once the mouse has been off both the icon and the popup for 300 ms, which is enough to cross the gap between them. With the mouse, `NIN_POPUPCLOSE` is ignored: it comes as soon as the mouse leaves the icon, even if it's on its way to the popup. For the keyboard, the popup closes on that message, or when another window comes to the front.
- **No flicker:** it's drawn out of sight and copied to the window in one step, and only when a row has changed.
- **It follows** the taskbar's scaling, with the user's size on top (see The size), and the light or dark setting for apps. The taskbar's own color is a separate setting.
- **If it can't be made or shown**, the icon gets `NIF_SHOWTIP` back, and Windows shows the summary.

## The menu

A right-click on the icon opens it (#20), and so does the popup's gear (#24). It's a window like the popup, as wide as it and drawn by the same `painter`. In `internal/tray`, `menu.go` has the layout, the keys and what a pick does to the teams, `menudraw.go` draws it, and `menuwindow.go` is the window.

- **All 30 teams are in a grid**, by abbreviation. The name of the one the mouse or keyboard is on is at the top right. The user's have a thick border, and the star that their games have in the popup.
- **There can be 3 teams**, so that each can have a row in the popup. Then the others are faded and can't be picked.
- **It stays open while teams are picked**, and each pick is saved right away, so the button isn't called Save or Done. Esc or a click elsewhere closes it.
- **See games goes to the popup**, to see the picks right away. It looks like the popup's chosen day, and the two bars are in the same place with the taskbar at the bottom, so the mouse is already on the popup. Where it isn't, or if the keyboard picked See games, the popup stays until another window comes to the front. **Quit app** says "app" because a plain Quit looked like the way out of the menu. It's in red, since it closes the app (#29).
- **Update available** (#51) is a button above the last three, with the dot that the gear has. It's only there when there's an update. `update.go` in `internal/tray` has what it says and does. If the download fails, it says so and tries again. If that fails too, it opens the website, where the downloads are. Whether there's a button is decided when the menu opens, so that nothing moves under the mouse.
- **A click too many on it does nothing.** Without a connection a download fails right away, so the second half of a double click would try again. Clicks are ignored for as long as a double click can take after the button changes.
- **Quit app asks first** (#42), in a box on top of the dimmed menu. Only Quit in there closes the app. Cancel and Esc go back to the menu, and closing the menu backs out too. It's drawn in the menu's own window, because another one would take the focus, which closes the menu. Cancel is lit first, so that Enter twice doesn't quit. A click on the dimmed part does nothing: if it backed out, the second half of a double click on Quit app would close the box right away.
- **A click too many can't quit the app.** The gear and See games are in the same place with the taskbar at the bottom, so clicking there again only goes back and forth, and Quit app is at the other end. A test checks that the gear is never over Quit app or Clear teams, and another that the box that asks is never over Quit app. Clicks are also ignored for as long as a double click can take after the popup and the menu change places, and after that box closes, since there are teams behind it.
- **Start with Windows** shows what Windows' own switch does (#27). That's read each time the menu opens, which is enough: the menu closes when the user goes to Windows' settings.
- **"(recommended)" and "why?"** follow Start with Windows as subtext (#32), in gray and much smaller than the rest, but never below 9 real pixels, or it couldn't be read at the smallest size. "why?" opens a box that gives the reason, which "recommended" alone doesn't. It works like the one that Quit app opens, but is kept apart from it in the code, so that a change to one can't make quitting less safe. A click on "why?" mustn't turn the switch on or off, though the rest of its row does, so `itemAt` looks for it first.
- **Size** has a basketball for each size, from the smallest up (#40). The current one is in full color with a light gold glow, and the others are dull. Sizes that don't fit on the screen aren't shown, and the rest fill the row (#43). They used to be there but faint, which didn't say why they couldn't be picked. The number is the size of the one the mouse or keyboard is on, or else the current one. See The size.
- **Keys:** the arrows and Tab move, and Space or Enter picks. There's an outline around the item they're on, since its fill alone is too faint to follow.
- **It takes the focus**, unlike the popup: that's how it gets keys, and how it knows that the user clicked elsewhere. It's hidden with `ShowWindow`, which gives the focus to another window. `SetWindowPos` would leave it with the hidden menu.
- **If it can't be shown or doesn't get the focus**, a right-click opens one of Windows' own menus instead, with only Quit, so that the user can always quit. That one doesn't ask. The gear leaves the popup as it is then, because that menu would have Quit right under the mouse.

## The size

The user can make the popup and the menu smaller or bigger than Windows' scaling does, from 80% to 200% (#40). `size.go` in `internal/tray` has the steps and picks the one to use.

- **It's one number.** Everything is laid out and drawn at a DPI, so a size only changes that: Windows' DPI times the size. At 100% nothing is different. The icon isn't part of it, since Windows decides how big that is.
- **A full day has to fit.** A size above 100% is only in the menu if the screen has room for 15 games in 8 rows, so it never hides a game. A 1080p screen allows 200% at Windows' 100%, 125% at 150%, and nothing above 100% at 200%. The menu is lower than that, so it fits too.
- **The user's pick is kept** when it doesn't fit, such as after a change of screen or scaling. The biggest that fits is used until it does again.
- **The menu changes right away**, by the same rules for where it goes, so it still lines up with the popup. That moves the basketball that was clicked, so clicks in the same place keep counting for that one until the mouse moves away. Otherwise a double click could pick another size, or See games.
- **`scale` never makes a line thinner than a pixel**, which matters below 100%.

## Starting with Windows

`internal/startup` does it (#27), with two keys under `HKCU\Software\Microsoft\Windows\CurrentVersion`. Neither needs an administrator.

- **`Run`** has the command that Windows runs, which can be 260 characters. If the exe's path is longer, the app can't start with Windows, and the switch stays off.
- **`Explorer\StartupApproved\Run`** has a mark for whether it's on. It's the one that Windows' own switches in Settings and Task Manager change. That's undocumented: the first byte is even for on and odd for off, and no mark means on. Firefox reads it the same way, and Electron writes it.
- **That mark is the only on/off setting**, so the menu and Windows always match. Turning it off keeps the command, or the app would vanish from Windows' list and couldn't be turned on there. That list calls the app tray-young, after its file, and an open Settings page only shows a change made in the menu once it's opened again.
- **Only a click on the switch changes the mark.** Starting the app adds the command the first time, noted as `StartupAdded` in `HKCU\Software\TrayYoung`, and later only corrects it. If the command was removed some other way, it stays gone until the user turns the switch on.
- **The command ends in `--startup`** (#47), which is how the app knows that the user didn't open it, so that no screen is shown. A command from before that is corrected when the app starts.
- **Only the installed copy adds itself**, here and to Installed apps, so trying a build doesn't change either.

## Settings

`internal/settings` keeps them in the registry, in `HKCU\Software\TrayYoung` (#8).

- **`Teams`** has the abbreviations of the user's teams, as in `BOS,OKC`. Ones that aren't among the 30 are ignored, and so are any after the first 3 by name. If it's missing or empty, there are none.
- **`Size`** has the size in percent, as a number (#40). If it's missing or isn't one of the steps, it's 100.
- **If saving fails**, the choice lasts until the app quits.
- Tests use a key of their own, never the user's.

## Installing

`internal/install` does it (#47), when the exe is opened without an argument. The app is installed for one user, in `%LOCALAPPDATA%\Programs\TrayYoung`, which needs no administrator.

| Started how | What it does |
|---|---|
| By the user, from anywhere else | Asks to install, and for the user's teams. If an older version is installed, only asks whether to update |
| By the user, and it's the installed copy, the same as it, or older | Starts the app if it isn't running, and says that it is |
| `--startup`, by Windows and after installing | Is the app |
| `--run` | Is the app, without installing it. It's for trying a build |
| `--uninstall`, from Installed apps | Uninstalls (see Uninstalling) |

- **Nothing is changed until the last question is answered.** Then the running app is closed, wherever it is, and its mutex is held until the new one is in place.
- **The old exe is replaced in one step**, by renaming the new one over it, so it's still whole if anything fails. Then it's started again, and the user can try again.
- **An older exe doesn't replace a newer one**, since it would be called an update. To go back, uninstall first. A prerelease is older than its full release (#51), so someone who tries `0.2.0-rc.1` is told about `0.2.0`. A build without a version always counts as an update.
- **Only the exe's contents are copied**, so the installed one doesn't have Windows' mark for downloads, which would make it warn again.
- **The licenses are built in**, since the user can open the exe by itself, such as from inside the zip. Go can't build in the repo's `LICENSE` from another folder, so `internal/install` has a copy, and a test checks that they're the same.
- **The Start menu shortcut** is how the user opens the app again after quitting it. If it can't be made, the rest still counts.
- **Skip leaves the teams as they are**, and the ones that are already saved start out picked.

### The screens

They're for installing and uninstalling, and in `internal/tray`, because they're drawn by the same `painter` as the popup and the menu. `screen.go` has what they say, the layout and the keys, `screendraw.go` draws them, and `screenwindow.go` is the window.

- **It's one window that changes**, in the middle of the main display. It has a taskbar button, unlike the popup, and no title bar, so it can be dragged by anything that can't be picked.
- **Only one can be open.** Opening another brings it to the front. An open one also keeps its exe in use, so an update would fail.
- **The main button is on the right**, and is lit first. For uninstalling that's Cancel. Esc backs out, and on the teams it goes back a screen.
- **They follow Windows' scaling, but not the user's size**, which is for the popup and the menu.
- **In light mode, the other buttons have an outline**, since their fill is hard to see on white. The popup's and the menu's have it too.
- **The window's title has all the text**, because screen readers can't read the picture.
- **They're for people who aren't technical.** When something fails, they say it in plain words, with a button to try again. More advice, such as restarting the PC, only comes once that has failed too. Windows' own errors, paths and permissions aren't shown.
- **If the window can't be made**, Windows' own message boxes ask the same, except for the teams.

## Uninstalling

`internal/uninstall` does it (#38), from Windows' Installed apps.

- **The entry** is `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\TrayYoung`, which needs no administrator. It's written at every start, but only by the installed copy (#47), so there's never a second one. An entry from before that can be for a copy in any folder, and still works.
- **It has no `InstallLocation`**, since other programs may take that for a folder that's all the app's.
- **Uninstall runs `tray-young.exe --uninstall`**, which asks and says how it went on the same screens as installing (#47). Cancel is the default.
- **The app is closed first**, with `WM_CLOSE` to its hidden window, and its mutex is held until everything is removed. Otherwise it could write its settings back. If it doesn't close, or the exe can't be moved, nothing is removed and the user can try again. After that, one part failing doesn't stop the others, and the user can try again to remove what's left.
- **The Start menu shortcut is removed** if it opens this exe.
- **Only the app's own files are deleted**: the exe, one left over from an update that was cut short, downloaded updates in the temp folder, and `LICENSE.txt` and `OFL.txt` if their contents are ours, since the folder could be Downloads. After changing a license, add its new hash to `licenses`; a test fails until you do. The folder is only deleted if it's empty, which isn't mentioned to the user, since it's almost always the app's own, and never if it's a drive or one of the user's own, such as Downloads.
- **The exe moves itself to the temp folder**, because Windows won't delete a running program but lets it be moved within its drive. If the temp folder is on another drive, it goes next to the app's folder. A hidden PowerShell deletes it once it has ended. If that fails, an unused file stays there. Having Windows delete it on closing (`FILE_FLAG_DELETE_ON_CLOSE`) was tried, and doesn't work for a running exe.
- **Windows' own record of the tray icon stays**, as it does for any app.

## Dependencies

- The Go standard library, plus `golang.org/x/sys` for calling Windows. Any other module needs a reason written here.
- **Barlow Condensed** ([SIL Open Font License](../internal/tray/font/OFL.txt)), from [Google Fonts](https://github.com/google/fonts/tree/main/ofl/barlowcondensed). Its one weight, SemiBold, adds about 110 KB to the exe. The license has to come with every copy of the font.
- **No cgo**, so building needs no C compiler.
- **staticcheck** catches bugs and dead code that `go vet` misses. It's a `tool` in `go.mod`, so everyone runs the same version, and it's never part of the exe. Its own dependencies are the `// indirect` lines.

## Style

- Keep code plain, and comment where a Go idiom or a Windows quirk isn't obvious.
- Every exported name has a doc comment that starts with the name.
- American English in code, docs and what users see.
- Open work in code is marked `// Issue #5: <short note>`, never `TODO`.

## Testing and CI

- Keep code that touches real windows thin, and move the logic around it into plain functions with tests. Prefer table-driven tests.
- Tests never use the network.
- `build.ps1` and CI run the same checks: `gofmt`, `go vet`, `staticcheck`, `go test`, then builds for x64 and ARM64. Change both together.
- **Pull requests that only change `.md` files skip `build`.** A quick job before it, `changes`, compares the files. Pushes to `main` and releases always run everything. Don't use `paths-ignore` for this: it skips the whole workflow, and the required check would stay pending and block the merge, while GitHub counts a skipped job as passed. If `changes` fails, `build` runs. A test that reads an `.md` file wouldn't run on these pull requests.
- CI keeps each build's exes for 7 days (`tray-young-x64` and `tray-young-arm64`), for trying a change on another PC.
- CI has a read-only token, and its actions are pinned to full commit SHAs. Only the job that publishes a release can write.
- **`main` only changes through a pull request whose CI passed**, for the maintainer too (#9). GitHub's rule looks for a check named `build`, which is the job in `ci.yml`. If that's renamed, no pull request can be merged until the rule is changed too.

## Releases

- **Pushing a version tag publishes a release** (#9), such as `v0.1.0`. One with a suffix, such as `v0.1.0-rc.1`, is a prerelease, for trying the real downloads first. The tag is the only place where the version is set. Go puts it in the exe, and Installed apps shows it (#38).
- `release.yml` runs `ci.yml` and publishes the exes that it built, so there's one set of build steps.
- **There's a zip for each processor**, `tray-young-x64.zip` and `tray-young-arm64.zip`, with the exe, the app's license and the font's. `SHA256SUMS.txt` has their checksums. The names have no version, so that they're the same in every release. **Don't change the zips' names, or the exe's in them**: every installed copy looks for those (#51).
- **A published release can't be changed**, neither its files nor its tag. GitHub locks them. To fix a mistake, publish a new version.
- **The exes aren't signed**, since a certificate costs money. So Windows may warn about them, which the README covers.
- **`docs/showcase.gif`**, at the top of the README, is made in a separate, private repo of the maintainer's (#34), whose README says how. The popup and menu in it are drawn by this app's own code, with sample games. When their look changes, render it again there and copy the new file here.
