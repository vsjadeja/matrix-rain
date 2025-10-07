# Matrix Raining Code

A beautiful Matrix-style digital rain effect implemented in Go using the Ebiten game engine. Features falling Japanese katakana characters with a glowing green aesthetic reminiscent of the iconic Matrix movie series.

## Screenshots

The program displays cascading green Japanese characters falling down the screen, creating the classic "digital rain" effect from The Matrix movies.

## Prerequisites

- Go 1.25.1 or higher
- Linux/macOS/Windows (cross-platform support via Ebiten)

## Installation

1. Clone or download this repository:
```bash
git clone <repository-url>
cd matrix-raining-code
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build the application:
```bash
go build -o matrix-rain main2.go
```

4. Run the application:
```bash
./matrix-rain
```

## Usage

### Running from Source
```bash
go run main2.go
```

### Building Executable
```bash
go build -o matrix-rain main2.go
./matrix-rain
```

### Keyboard Controls
- **ESC** or close window to exit the program

## Configuration

You can customize the Matrix rain effect by modifying the constants in `main2.go`:

```go
const (
    screenWidth  = 1920    // Screen width in pixels
    screenHeight = 1080    // Screen height in pixels
    fontSize     = 24      // Size of characters
    columnCount  = 75      // Number of falling columns
)
```

### Character Update Speed
Modify the character change interval in the `Update()` method:
```go
// Update characters every 200ms for slower character changes
if now.Sub(g.columns[i].lastUpdate) > 200*time.Millisecond {
```

- `100ms` - Fast character changes
- `200ms` - Default (recommended)
- `500ms` - Slow character changes
- `1000ms` - Very slow character changes

### Colors
Customize the color scheme in the `Draw()` method:
```go
clr := color.RGBA{0, 255, 70, 255}        // Regular characters (green)
clr = color.RGBA{180, 255, 180, 255}      // Head characters (bright green)
fade := color.RGBA{0, 0, 0, 50}           // Background fade effect
```

## Technical Details

### Dependencies
- **Ebiten v2.8.8** - 2D game engine for Go
- **golang.org/x/image** - Extended image processing
- **Embedded font** - NotoSansJP-Regular.ttf for Japanese character rendering

### Architecture
- `Column` struct: Manages individual falling character streams
- `Game` struct: Implements Ebiten's game interface
- Embedded font system: No external font file dependencies
- Time-based character updates: Prevents flickering and controls animation speed

### Performance Features
- **Embedded font**: Font data is compiled into the binary
- **Controlled updates**: Characters update at fixed intervals, not every frame
- **Efficient rendering**: Uses Ebiten's optimized drawing operations
- **Memory efficient**: Reuses character arrays instead of constant allocation

## File Structure

```
matrix-raining-code/
├── main2.go                    # Main application (Ebiten version)
├── main.go                     # Terminal version (alternative)
├── NotoSansJP-Regular.ttf      # Japanese font file (embedded)
├── go.mod                      # Go module definition
├── go.sum                      # Dependency checksums
└── README.md                   # This file
```

## Building for Different Platforms

### Linux
```bash
GOOS=linux GOARCH=amd64 go build -o matrix-rain-linux main2.go
```

### Windows
```bash
GOOS=windows GOARCH=amd64 go build -o matrix-rain.exe main2.go
```

### macOS
```bash
GOOS=darwin GOARCH=amd64 go build -o matrix-rain-macos main2.go
```

## How to set as screen backgroun?

### Linux using xwinwrap on X11 sessions
```bash
xwinwrap -fs -ni -nf -b -un -- /home/path/to/matrix-rain

Autostart on Login

nano ~/.config/autostart/matrix-rain.desktop

[Desktop Entry]
Type=Application
Exec=/home/path/to/matrix-rain
Hidden=false
NoDisplay=false
X-GNOME-Autostart-enabled=true
Name=Matrix Rain Wallpaper
Comment=Live Matrix rain wallpaper
```

### How to stop it?
```bash
To stop it, find xwinwrap

ps aux | grep xwinwrap

kill <PID_of_xwinwrap> 

rm ~/.config/autostart/matrix-rain.desktop
```

## Troubleshooting

### Common Issues

1. **Font not loading**: Ensure `NotoSansJP-Regular.ttf` is in the same directory as the source code
2. **Performance issues**: Reduce `columnCount` or increase character update interval
3. **Screen size issues**: Adjust `screenWidth` and `screenHeight` constants

### System Requirements
- Minimum: 2GB RAM, integrated graphics
- Recommended: 4GB RAM, dedicated graphics card
- Display: Any resolution (defaults to 1920x1080)

## Contributing

Feel free to contribute improvements:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

### Ideas for Contributions
- Color themes and customization
- Sound effects
- Interactive elements
- Performance optimizations
- Additional character sets (Arabic, Cyrillic, etc.)

## License

This project is open source. Feel free to use, modify, and distribute.

## Acknowledgments

- Inspired by The Matrix movie trilogy
- Built with the excellent [Ebiten](https://ebiten.org/) game engine
- Uses Noto Sans Japanese font for authentic character rendering

## Version History

- **v1.0** - Initial release with basic falling characters
- **v1.1** - Added embedded fonts and performance optimizations
- **v1.2** - Improved character update timing and visual effects

---
