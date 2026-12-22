# openCP3

Unofficial app for the little screen on the PCCooler DC360 Pro ARGB Display cooler. The official one only let me do so much, so this one lets you lay the screen out however you want.

![editor](docs/editor.png)

It's a beta. It has only been used on one PC with one DC360 Pro (firmware V1.2.3). If you have a different PCCooler with a screen it might work, open an issue and say how it goes.

## Install

1. Quit the official CPS app from the tray and turn off its start with Windows option. Only one program can use the screen at a time.
2. Get `openCP3-Setup.exe` from [Releases](../../releases) and run it. No admin needed.
3. The editor opens. After that it lives in the tray.

The installer isn't signed, so Windows might warn you about it or block it. You can also build it yourself, see below.

## Features

![layouts](docs/layouts.png)

- CPU load, GPU load and temp, RAM, VRAM, disk, network, top apps, clock, date, text, and the current Spotify song
- numbers, bars, blocks, rings or graphs
- pictures, GIFs or a live window as the background
- switch layouts when a game or app is running
- slideshow, and dimming at night
- warning on the screen when the GPU gets hot
- undo, copy and paste, snapping, import and export

GPU stats only work on NVIDIA cards right now.

It only sends pictures to the screen. It does not control the pump or fans, set those in your BIOS.

CPU temp, pump speed and fan speed need a driver to read, and this doesn't install one. If you already run LibreHardwareMonitor with the web server on port 8085 they show up on their own.

Not tested yet:

- "Extra screen" installs [Virtual Display Driver](https://github.com/VirtualDrivers/Virtual-Display-Driver) so you can drag windows onto the cooler
- the SignalRGB plugin in `extras`

Settings are saved in `%LOCALAPPDATA%\openCP3`. No accounts and nothing gets sent anywhere. The editor is a local page on `127.0.0.1:17630`.

## Building

Needs Go 1.24 or newer. The libraries are in `third`.

```
GOOS=windows go build -trimpath -ldflags "-H windowsgui -s -w" -o openCP3.exe .
makensis installer/openCP3.nsi
```

`fake_cooler.py` pretends to be the cooler so you can work on it on Linux without one:

```
python3 fake_cooler.py &
COOLER_PORT=127.0.0.1:9555 go run .
```

Notes on how the screen talks over USB are in [docs/PROTOCOL.md](docs/PROTOCOL.md).

## License

MIT. Library licenses are in `THIRD_PARTY.txt`.

Not made by or connected to PCCooler or CPS.
