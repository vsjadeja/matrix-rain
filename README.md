# Matrix Raining Code

A Matrix-style digital rain effect written in Go with the Ebiten game engine. Streams of Japanese katakana, digits and symbols fall down the screen with glowing heads, fading trails, and a cyan "neural scan" pulse that sweeps across the rain every so often.

It can run as a normal fullscreen program or as an idle screensaver on GNOME.

## Features

- **Glowing heads**: the leading glyph of each stream has a soft green halo
- **Fading trails**: each stream fades from bright green at the head to dark green at the tail
- **Glyph flicker**: individual characters mutate at random, so the rain looks alive
- **Neural scan pulse**: a cyan band sweeps down the screen at random intervals (5–30 seconds) and lights up the glyphs it passes
- **Fits any screen**: the size comes from your monitor, and the number of columns scales with the width
- **Screensaver mode**: runs fullscreen and exits on any keyboard or mouse input

## Prerequisites

- Go 1.25.1 or higher
- Linux, macOS or Windows (Ebiten is cross-platform)
- For the screensaver script: GNOME (it uses GNOME's idle monitor over D-Bus)

## Installation

```bash
git clone <repository-url>
cd matrix-rain
go build -o matrix-rain .
```

## Usage

### Run it

```bash
./matrix-rain
```

This opens a borderless window the size of your monitor. The window has no close button, so stop it with `pkill matrix-rain` or by stopping the process from the terminal that started it.

### Screensaver mode

```bash
./matrix-rain -screensaver
```

Runs fullscreen with the mouse cursor hidden, and exits on any key press, mouse click, scroll or mouse movement. Input is ignored for the first second so that starting it doesn't immediately close it.

## Using it as a screensaver (GNOME)

GNOME has no built-in screensaver, so `screensaver.sh` does the job: it checks how long you've been idle every 5 seconds and starts `matrix-rain -screensaver` once you've been idle long enough.

```bash
./screensaver.sh        # start after 10 minutes idle (default)
./screensaver.sh 5      # start after 5 minutes idle
```

It does not start while an app is blocking idle, for example a video player or a presentation.

### Start it automatically at login

Create `~/.config/autostart/matrix-rain-screensaver.desktop`:

```ini
[Desktop Entry]
Type=Application
Name=Matrix Rain Screensaver
Comment=Starts the Matrix rain after 10 minutes of inactivity
Exec=/path/to/matrix-rain/screensaver.sh 10
X-GNOME-Autostart-enabled=true
NoDisplay=true
```

Change the `10` in `Exec=` to set a different idle time.

### Turn it off

```bash
rm ~/.config/autostart/matrix-rain-screensaver.desktop
pkill -f screensaver.sh
```

### Notes

- This is visual only. It does **not** lock your screen; GNOME's own lock settings work as before.
- If GNOME's "Screen Blank" delay (Settings → Power) is shorter than the screensaver's idle time, the screen goes blank before the rain appears. Set the screensaver's idle time below the blank delay, or set blanking to "Never".

## Configuration

All settings are constants at the top of `main.go`:

```go
const (
    fontSize      = 24 // Size of the characters
    columnSpacing = 25 // Horizontal pixels between columns

    flickerChance = 0.03             // Chance per tick that a glyph changes
    pulseMinGap   = 5 * time.Second  // Shortest wait between scan pulses
    pulseMaxGap   = 30 * time.Second // Longest wait between scan pulses
    pulseSpeed    = 14               // Pixels per tick the pulse moves
    pulseWidth    = 120              // Height of the pulse band

    screensaverGrace = 60 // Ticks to ignore input after the screensaver starts
    mouseThreshold   = 8  // Pixels the mouse must move to exit the screensaver
)
```

- **Fewer or more columns**: raise or lower `columnSpacing`
- **Calmer or busier flicker**: lower or raise `flickerChance` (`0.01` is calm, `0.1` is frantic)
- **Character set**: edit the `glyphs` variable

### Colors

Colors are defined at the start of `Draw()`:

```go
bright := color.RGBA{0, 255, 70, 255}   // Trail near the head
dark := color.RGBA{0, 50, 15, 255}      // End of the trail
head := color.RGBA{220, 255, 220, 255}  // Leading glyph
glow := color.RGBA{0, 255, 120, 60}     // Halo around the leading glyph
cyan := color.RGBA{80, 230, 255, 255}   // Scan pulse
```

## Technical Details

### Dependencies

- **Ebiten v2.8.8**: 2D game engine for Go
- **golang.org/x/image**: font loading and rendering
- **NotoSansJP-Regular.ttf**: embedded in the binary, so no font file is needed at runtime

### How it works

- `Column`: one falling stream with its position, speed, length and characters
- `Game`: implements Ebiten's `Update` / `Draw` / `Layout` interface and holds the columns and pulse state
- When a column falls off the bottom, it is replaced by a new one with a random length and speed
- In screensaver mode, `Update` returns `ebiten.Termination` as soon as user input is detected

## File Structure

```
matrix-rain/
├── main.go                 # The program
├── screensaver.sh          # GNOME idle watcher that launches the screensaver
├── NotoSansJP-Regular.ttf  # Japanese font (embedded at build time)
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
└── README.md               # This file
```

## Building for Different Platforms

```bash
GOOS=linux   GOARCH=amd64 go build -o matrix-rain-linux .
GOOS=windows GOARCH=amd64 go build -o matrix-rain.exe .
GOOS=darwin  GOARCH=amd64 go build -o matrix-rain-macos .
```

Ebiten needs cgo on some platforms, so cross-compiling may need extra setup. Building on the target platform is the simplest option.

## Troubleshooting

1. **Screensaver never starts**: check that `screensaver.sh` is running (`pgrep -af screensaver.sh`) and that no app is blocking idle.
2. **Screensaver won't close**: run `pkill matrix-rain` from another terminal or a TTY (Ctrl+Alt+F3).
3. **Slow or choppy**: increase `columnSpacing` or lower `flickerChance`.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

### Ideas for Contributions

- Color themes
- Interactive elements
- Additional character sets (Arabic, Cyrillic, etc.)
- Screensaver support for other desktops (KDE, X11 window managers)

## License

This project is open source. Feel free to use, modify, and distribute.

## Acknowledgments

- Inspired by The Matrix movie trilogy
- Built with the [Ebiten](https://ebitengine.org/) game engine
- Uses the Noto Sans Japanese font

## Version History

- **v1.0**: Initial release with basic falling characters
- **v1.1**: Added embedded fonts and performance optimizations
- **v1.2**: Improved character update timing and visual effects
- **v1.3**: Glowing heads, fading trails, per-glyph flicker, neural scan pulse, automatic screen size and GNOME screensaver mode
