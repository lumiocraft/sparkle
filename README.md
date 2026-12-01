<h1 align="center">✨ Lumio Sparkle</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/lumio-sparkle/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/lumio-sparkle/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/lumio-sparkle?color=555555" alt="License"></a>
  <a href="https://github.com/lumiocraft/lumio-sparkle/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/lumio-sparkle?color=555555" alt="Release"></a>
</p>

<p align="center">
  A tiny, cute mouse trail for your desktop. Pick a mood, move your mouse, and leave a little magic behind.<br>
  Under 3 MB, nearly zero CPU when you are not moving, and it never touches your clicks.
</p>

<p align="center">
  <img src="docs/demo.gif" alt="Lumio Sparkle demo: fireflies, stardust, hearts, bubbles and a ribbon following the cursor" width="560">
</p>

<p align="center"><sub>The demo is rendered by the same engine that runs on your desktop (see <a href="#try-it-without-installing-anything">below</a>).</sub></p>

## Themes

| | |
|---|---|
| **Fireflies** | flat warm dots that drift and fade (default) |
| **Stardust** | little warm pastel stars that spin and fall |
| **Hearts** | soft pink hearts that float up |
| **Bubbles** | plain ring bubbles that wobble upward |
| **Ribbon** | a ribbon that slides between red, orange, yellow and green (was called Rainbow; the old name still works) |

![All themes](docs/themes.png)

## Install

1. Download the zip for your PC from the [latest release](../../releases/latest) (`amd64` for most PCs, `arm64` for Windows on ARM).
2. Unzip it and double click `lumio-sparkle.exe`.
3. A cream star on a terracotta disc appears in the system tray (near the clock). Move your mouse. That is it.

No installer, no admin rights, no account, no network access. Delete the folder to remove it.

If Windows SmartScreen says "unknown publisher", click **More info**, then **Run anyway**. The exe is not code signed because that costs money. You can read every line of the source here, or build it yourself (below).

## Use

| Action | What it does |
|---|---|
| Right click the tray icon | Menu: change theme, pause, start with Windows, quit |
| Left click the tray icon | Pause or resume |

Your theme and pause state are remembered in `%AppData%\Lumio\sparkle.json`.

Command line options (optional):

```
lumio-sparkle --theme hearts       start with a theme
lumio-sparkle --list-themes        list theme names
lumio-sparkle --version
lumio-sparkle --selftest           run the built in check of the overlay and exit
lumio-sparkle --render-demo DIR    write demo frames as PNG (any OS)
```

## Why it is light

- The trail lives in one small click through window that is only as big as the live particles. When nothing is moving, the window is hidden and the app wakes 25 times a second to check the cursor.
- At most 320 particles at once, no matter how fast you move.
- Pure Go, standard library only. No frameworks, no web view, no background services, no telemetry.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.21 or newer.

```
git clone https://github.com/lumiocraft/lumio-sparkle
cd lumio-sparkle
go test ./...
go build -ldflags "-s -w -H=windowsgui" -o lumio-sparkle.exe ./cmd/lumio-sparkle
```

You can cross compile from any OS with `GOOS=windows GOARCH=amd64 go build ...`.

### Try it without installing anything

The particle engine has no operating system code, so it runs everywhere:

```
go run ./cmd/lumio-sparkle --render-demo ./demo
```

That writes PNG frames of every theme into `./demo`. The GIF above was made from them.

## How it is tested

- `go test ./...` covers the engine (spawn spacing, particle cap, teleport jumps, bad numbers, bounds, premultiplied alpha, deterministic output) and the settings file.
- On every push, GitHub Actions runs the tests on Linux and Windows, then starts the real overlay on a Windows runner with `--selftest`: it drives every theme through the actual window and pixel buffer, checks pause and resume, and checks that the window hides when the trail fades.
- Not covered: multi monitor layouts and exclusive full screen games (those draw over the overlay). Reports welcome.

## Known limits

- Windows 10 and 11 only for now. macOS and Linux overlays are planned, the engine is ready.
- Games in exclusive full screen mode hide the overlay. Borderless windowed mode works.

## Project layout

```
engine/            particle engine and software renderer (portable, tested)
cmd/lumio-sparkle/ Windows tray app, settings, demo renderer
docs/              README images
```

## License

[MIT](LICENSE). Made with care under the Lumio name.
