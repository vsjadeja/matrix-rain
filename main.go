package main

import (
	_ "embed"
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed NotoSansJP-Regular.ttf
var fontData []byte

const (
	screenWidth  = 1920
	screenHeight = 1080
	fontSize     = 24 // Change this to make text bigger
	columnCount  = 75
)

var matrixFont font.Face
var katakana = []rune("アイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワヲン")

type Column struct {
	x          int
	y          int
	speed      int
	length     int
	chars      []rune
	lastUpdate time.Time
}

type Game struct {
	columns []Column
}

func NewGame() *Game {
	rand.Seed(time.Now().UnixNano())
	columns := make([]Column, columnCount)
	for i := 0; i < columnCount; i++ {
		length := 5 + rand.Intn(10)
		chars := make([]rune, length)
		for j := 0; j < length; j++ {
			chars[j] = katakana[rand.Intn(len(katakana))]
		}
		columns[i] = Column{
			x:          i * (screenWidth / columnCount),
			y:          rand.Intn(screenHeight),
			speed:      2 + rand.Intn(5),
			length:     length,
			chars:      chars,
			lastUpdate: time.Now(),
		}
	}
	return &Game{columns: columns}
}

func (g *Game) Update() error {
	now := time.Now()
	for i := range g.columns {
		g.columns[i].y += g.columns[i].speed
		if g.columns[i].y > screenHeight+g.columns[i].length*int(fontSize) {
			g.columns[i].y = -g.columns[i].length * int(fontSize)
		}

		// Update characters every 200ms for slower character changes
		if now.Sub(g.columns[i].lastUpdate) > 200*time.Millisecond {
			for j := 0; j < g.columns[i].length; j++ {
				g.columns[i].chars[j] = katakana[rand.Intn(len(katakana))]
			}
			g.columns[i].lastUpdate = now
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw semi-transparent black rectangle for fading trail
	fade := color.RGBA{0, 0, 0, 50}
	screen.Fill(fade)

	for _, col := range g.columns {
		for i := 0; i < col.length; i++ {
			y := col.y - i*int(fontSize)
			if y < 0 || y > screenHeight {
				continue
			}
			ch := string(col.chars[i])
			clr := color.RGBA{0, 255, 70, 255}
			if i == 0 {
				// Bright head character
				clr = color.RGBA{180, 255, 180, 255}
			}
			text.Draw(screen, ch, matrixFont, col.x, y, clr)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	// Use embedded TTF font
	f, err := opentype.Parse(fontData)
	if err != nil {
		log.Fatal(err)
	}
	matrixFont, _ = opentype.NewFace(f, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})

	game := NewGame()
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Matrix Rain")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)
	ebiten.SetWindowDecorated(false)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
