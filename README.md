# openCP3

Free, unofficial Windows software for the screen on the PCCooler (CPS) DC360 Pro ARGB Display cooler. PCCooler's official CPS app only let me do so much, so this one lets you lay the screen out however you want: temps, a clock, album covers, pictures or video.

[Website](https://ferrarogage.github.io/openCP3/) | [Download](../../releases)

![editor](docs/editor.png)

It's a beta. It has only been used on one PC with one DC360 Pro (firmware V1.2.3). If you have a different PCCooler with a screen it might work, open an issue and say how it goes.

## Install

1. Quit the official CPS app from the tray and turn off its start with Windows option. Only one program can use the screen at a time.
2. Get `openCP3-Setup.exe` from [Releases](../../releases) and run it. No admin needed.
3. The editor opens. After that it lives in the tray.

The installer isn't signed, so Windows might warn you about it or block it. You can also build it yourself, see below.

## Features

![layouts](docs/layouts.png)

- CPU load, GPU load and temp, RAM, VRAM, disk, network, top apps, clock, date, text, and what is playing, with the album cover flat, on a turning record, or on a CD (Spotify, browsers and most players)
- numbers, bars, blocks, filled blocks, rings, half circles, needle dials, upright bars, dots, trend lines or graphs
- clocks that are digital, stacked, flip cards, a watch face, orbiting dots or written in words, plus a month calendar and a countdown to a date
- ten background patterns, outlined text, colors that shift as a reading rises
- its own window with search (Ctrl+F) for widgets, layouts and every setting, and a short setup guide on first run
- pictures, GIFs, a YouTube link, a video file or a live window as the background. Drag it around and scroll to zoom
- 67 templates in 8 categories (music, stats, clocks, gaming and so on), in any of 8 color sets. Save your own too
- CPU, GPU, memory, network, clock, music, text and shapes, sorted into menus. Swap what a widget shows and it keeps its size and style
- change nearly everything about a widget: font, color, name, scale, thickness, box, border, tilt, see-through, a warning color when it gets high
- put live values in text, like `GPU {gputemp}`
- drag widgets, pictures and video links straight onto the screen
- switch layouts when a game or app is running
- slideshow, and dimming at night
- warning on the screen when the GPU gets hot
- undo, copy and paste, snapping, import and export

GPU stats only work on NVIDIA cards right now.

It only sends pictures to the screen. It does not control the pump or fans, set those in your BIOS.

CPU temp, pump speed and fan speed need a driver to read, and this doesn't install one. If you already run LibreHardwareMonitor with the web server on port 8085 they show up on their own.

Not tested yet:

- "Extra screen" installs [Virtual Display Driver](https://github.com/VirtualDrivers/Virtual-Display-Driver) so you can drag windows onto the cooler
- the SignalRGB add-on inside SignalRGB itself (the app's side of it is tested)

Settings are saved in `%LOCALAPPDATA%\openCP3`. No accounts and no tracking. It goes online for two things: checking this repo for updates, and playing YouTube if you use a video link. The editor is a local page on `127.0.0.1:17630`.

The editor has two arrangements (menus on top, or Studio) and six color themes, three light and three dark. It can follow Windows. All of it is in Settings.

![Studio look](docs/studio.png)

![The setup guide on first run](docs/guide.png)

## Updates

It checks the releases here every half hour and installs a new one once the editor is closed. The download has to match the checksum GitHub lists or it gets thrown out. Turn it off in Settings.

## Video backgrounds

A video plays muted in a hidden Edge window using YouTube's normal embed player, and the app copies the picture from there. Nothing is downloaded. Some videos don't allow embedding and won't play. That way gives up to 10 pictures a second, depending on what the cooler keeps up with.

For real smooth motion use a video file or a GIF and turn on Smooth under Background. The app turns up to 30 seconds of it into a clip, uploads it once, and the cooler plays it by itself at 30 frames a second with your widgets on top.

## SignalRGB

![A frame around the screen that follows SignalRGB](docs/rgb.png)

In openCP3 open Settings and click Install the add-on, then restart SignalRGB and add "openCP3 cooler screen" to your layout. After that:

- turn on Colors from SignalRGB for any widget, and your effect shows through it
- add a Shape (outline, corners, ring, hexagon, diamond, triangle or line) and split it into separate lights if you want. Each light takes the color at its own spot

You don't need SignalRGB's fan or pump control for this, and it's safer to leave the pump to your BIOS.

Other programs can send colors too: UDP to `127.0.0.1:17631`, the bytes `CS2`, width, height, then red, green, blue for each light, row by row.

## CPU temperature

Windows only gives CPU temperature to programs with a driver, and this app doesn't install one. It reads it from a program you already run:

- [Argus](https://github.com/Ray-lea/Argus): open its Settings, AI access, and turn on Allow AI clients. Reading only, on this PC only. This gives CPU power and speed too.
- LibreHardwareMonitor, with its web server on.

## White flashes

The cooler gets overwhelmed when a lot of the picture changes, and flashes white. The app simplifies busy pictures and slows down to avoid that. If you still see it, set Picture detail to Low in Settings.

## Building

Needs Go 1.26 or newer. The libraries are in `third`.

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

GitHub builds every push to main and tries the installer on Windows. When the version in `update.go` goes up and that passes, it publishes a new release with the text in `NOTES.md`.
