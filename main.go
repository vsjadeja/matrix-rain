package main

import (
	_ "embed"
	"flag"
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed NotoSansJP-Regular.ttf
var fontData []byte

const (
	fontSize      = 24 // Change this to make text bigger
	columnSpacing = 25 // horizontal pixels between columns

	flickerChance = 0.03             // chance per tick that a glyph mutates
	pulseMinGap   = 5 * time.Second  // shortest wait between neural scan pulses
	pulseMaxGap   = 30 * time.Second // longest wait between neural scan pulses
	pulseSpeed    = 14               // pixels per tick the pulse travels
	pulseWidth    = 120              // height of the glowing pulse band

	screensaverGrace = 60 // ticks to ignore input after starting, so the launch itself doesn't exit
	mouseThreshold   = 8  // pixels the mouse must move to exit the screensaver
)

// Screen size is taken from the current monitor at startup; these are fallbacks.
var screenWidth, screenHeight = 1920, 1080

var matrixFont font.Face
var glyphs = []rune("アイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワヲン")

type Column struct {
	x      int
	y      int
	speed  int
	length int
	chars  []rune
}

type Game struct {
	columns   []Column
	pulseY    float64
	nextPulse time.Time

	screensaver bool // exit on any keyboard or mouse input
	ticks       int
	mouseX      int
	mouseY      int
}

func randomGlyph() rune {
	return glyphs[rand.Intn(len(glyphs))]
}

func newColumn(x int) Column {
	length := 5 + rand.Intn(15)
	col := Column{
		x:      x,
		speed:  2 + rand.Intn(5),
		length: length,
		chars:  make([]rune, length),
	}
	for j := range col.chars {
		col.chars[j] = randomGlyph()
	}
	return col
}

// randomPulseGap picks a random wait between pulseMinGap and pulseMaxGap.
func randomPulseGap() time.Duration {
	return pulseMinGap + time.Duration(rand.Int63n(int64(pulseMaxGap-pulseMinGap)))
}

func NewGame() *Game {
	columnCount := screenWidth / columnSpacing
	columns := make([]Column, columnCount)
	for i := 0; i < columnCount; i++ {
		columns[i] = newColumn(i * columnSpacing)
		columns[i].y = rand.Intn(screenHeight)
	}
	return &Game{columns: columns, pulseY: -pulseWidth, nextPulse: time.Now().Add(randomPulseGap())}
}

// userActive reports whether a key, mouse button, scroll, or mouse movement happened.
func (g *Game) userActive() bool {
	g.ticks++
	x, y := ebiten.CursorPosition()
	if g.ticks <= screensaverGrace {
		g.mouseX, g.mouseY = x, y
		return false
	}
	if len(inpututil.AppendJustPressedKeys(nil)) > 0 {
		return true
	}
	for b := ebiten.MouseButton0; b <= ebiten.MouseButtonMax; b++ {
		if inpututil.IsMouseButtonJustPressed(b) {
			return true
		}
	}
	if wx, wy := ebiten.Wheel(); wx != 0 || wy != 0 {
		return true
	}
	dx, dy := x-g.mouseX, y-g.mouseY
	return dx*dx+dy*dy > mouseThreshold*mouseThreshold
}

func (g *Game) Update() error {
	if g.screensaver && g.userActive() {
		return ebiten.Termination
	}

	for i := range g.columns {
		col := &g.columns[i]
		col.y += col.speed
		if col.y > screenHeight+col.length*fontSize {
			*col = newColumn(col.x)
			col.y = 0
		}

		// Individual glyphs flicker instead of the whole column changing at once
		for j := range col.chars {
			if rand.Float64() < flickerChance {
				col.chars[j] = randomGlyph()
			}
		}
	}

	// Neural scan pulse sweeps down the screen periodically
	if g.pulseY < float64(screenHeight+pulseWidth) {
		g.pulseY += pulseSpeed
	} else if time.Now().After(g.nextPulse) {
		g.pulseY = -pulseWidth
		g.nextPulse = time.Now().Add(randomPulseGap())
	}
	return nil
}

// lerp blends two colors by t in [0,1].
func lerp(a, b color.RGBA, t float64) color.RGBA {
	mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)

	bright := color.RGBA{0, 255, 70, 255}
	dark := color.RGBA{0, 50, 15, 255}
	head := color.RGBA{220, 255, 220, 255}
	glow := color.RGBA{0, 255, 120, 60}
	cyan := color.RGBA{80, 230, 255, 255}

	for _, col := range g.columns {
		for i := 0; i < col.length; i++ {
			y := col.y - i*fontSize
			if y < 0 || y > screenHeight+fontSize {
				continue
			}
			ch := string(col.chars[i])

			// Trail fades from bright green near the head to dark at the tail
			clr := lerp(bright, dark, float64(i)/float64(col.length))

			// Glyphs inside the pulse band light up
			if d := math.Abs(float64(y) - g.pulseY); d < pulseWidth/2 {
				clr = lerp(clr, cyan, 1-d/(pulseWidth/2))
			}

			if i == 0 {
				// Soft glow around the bright head character
				for _, o := range [][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {-1, -1}, {1, 1}, {-1, 1}, {1, -1}} {
					text.Draw(screen, ch, matrixFont, col.x+o[0], y+o[1], glow)
				}
				clr = head
			}
			text.Draw(screen, ch, matrixFont, col.x, y, clr)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	screensaver := flag.Bool("screensaver", false, "run fullscreen and exit on any input")
	flag.Parse()

	// Use embedded TTF font
	f, err := opentype.Parse(fontData)
	if err != nil {
		log.Fatal(err)
	}
	matrixFont, err = opentype.NewFace(f, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal(err)
	}

	if m := ebiten.Monitor(); m != nil {
		if w, h := m.Size(); w > 0 && h > 0 {
			screenWidth, screenHeight = w, h
		}
	}

	game := NewGame()
	game.screensaver = *screensaver
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowPosition(0, 0)
	ebiten.SetWindowTitle("Matrix Rain")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)
	ebiten.SetWindowDecorated(false)
	if *screensaver {
		ebiten.SetFullscreen(true)
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
