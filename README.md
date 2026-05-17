# Keep Wake Up

A Windows desktop tool built with `Go + Gio + systray` that keeps your machine awake by nudging the mouse at configurable intervals.

## How it works

1. Reads current cursor position
2. Moves cursor by a small pixel offset
3. Moves it back immediately

## Features

- System tray resident application
- Starts hidden to tray (double-click exe to launch)
- Enable/Disable from tray menu or settings window
- Configurable time interval and pixel offset
- Config persisted to user config directory

## Tray Menu

- `Move Mouse Now` - trigger one-time nudge
- `Enable` / `Disable` - toggle auto nudge
- `Minimize Window` - hide window to tray
- `Quit` - exit application

## Settings Window

- Enable checkbox (auto-hides window when checked)
- Time interval adjustment (minutes)
- Pixel offset adjustment
- Reset to defaults

## Default Settings

- Interval: `10` minutes
- Pixel offset: `1` pixel
- Enabled: `true`

## Config File

Configuration is stored in:

```
C:\Users\<User>\AppData\Roaming\keep-wake-up\config.json
```

## Requirements

- Windows
- Go 1.25+

## Build

```powershell
go build -o .\keep-wake-up.exe .\cmd\keep-wake-up
```

## Run

```powershell
.\keep-wake-up.exe
```

Window will be hidden to tray. Click tray icon to show settings.

## Project Structure

```
cmd/keep-wake-up/      entrypoint
internal/app/          tray, window UI, controller
internal/config/       config load/save
internal/mouse/        mouse nudge service
```
