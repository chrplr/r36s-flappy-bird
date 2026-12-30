// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io/fs"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
)

var birdColors = []string{"yellow", "blue", "red"}

// The wing beat: the pictures of the bird, each shown for wingSec.
var wingCycle = []string{"up", "mid", "down", "mid"}

const (
	wingSec = 0.1

	scoreY = 50.0  // top of the score
	overY  = 120.0 // top of "Game Over"
	msgY   = 61.0  // top of the "Get Ready" picture

	stripeW = 24 // period of the stripes of the ground
)

// loadImages loads every picture into the GPU, so that none is loaded during
// play.
func loadImages() {
	names, _ := fs.Glob(imagesFS, "images/*.png")
	for _, n := range names {
		if app.Screen.Texture(strings.TrimSuffix(strings.TrimPrefix(n, "images/"), ".png")) == nil {
			log.Printf("cannot load %s", n)
		}
	}
}

// blitTurned draws a picture with its top left corner at (x, y), turned by angle
// degrees clockwise about its centre, or flipped.
func blitTurned(name string, x, y, angle float64, flip sdl.FlipMode) {
	tex := app.Screen.Texture(name)
	if tex == nil {
		return
	}
	dst := sdl.FRect{X: float32(x), Y: float32(y), W: float32(tex.W), H: float32(tex.H)}
	app.Renderer().RenderTextureRotated(tex, nil, &dst, angle, nil, flip)
}

// blitMiddle draws a picture centred horizontally.
func blitMiddle(name string, y float64) {
	w, _ := app.Screen.Size(name)
	app.Screen.Blit(name, (worldW-w)/2, y)
}

// blitTiled repeats a picture from x to the right edge of the screen.
func blitTiled(name string, x, y float64) {
	w, _ := app.Screen.Size(name)
	if w == 0 {
		return
	}
	for ; x < worldW; x += w {
		app.Screen.Blit(name, x, y)
	}
}

// tilt is the angle of a bird of vertical speed vy: 20° up after a flap, 60°
// down at full speed.
func tilt(vy float64) float64 {
	if vy < 0 {
		return -20 * vy / flapV
	}
	return 60 * vy / maxFall
}

// drawGame draws a frame of the game. Positions are rounded to whole pixels, to
// keep the pictures sharp.
func drawGame(g *Game) {
	background := "background-day"
	if g.Look.Night {
		background = "background-night"
	}
	blitTiled(background, 0, 0)

	pipe := "pipe-green"
	if g.Look.Red {
		pipe = "pipe-red"
	}
	_, pipeH := app.Screen.Size(pipe)
	// Rounding the scroll, rather than each position, moves the pipes and the
	// ground together.
	scroll := math.Round(g.Scroll)
	for _, p := range g.Pipes {
		x := math.Round(p.X+g.Scroll) - scroll
		top := math.Round(p.GapTop)
		blitTurned(pipe, x, top-pipeH, 0, sdl.FLIP_VERTICAL)
		app.Screen.Blit(pipe, x, math.Round(p.GapTop+p.Gap))
	}
	blitTiled("base", -math.Mod(scroll, stripeW), groundY)

	if g.State == Ready {
		blitMiddle("message", msgY)
	}

	y, angle, wing := g.Y, 0.0, "mid"
	if g.State == Ready {
		y += 6 * math.Sin(2*math.Pi*g.Clock)
	} else {
		angle = tilt(g.V)
	}
	if g.State == Ready || g.State == Playing {
		wing = wingCycle[int(g.Clock/wingSec)%len(wingCycle)]
	}
	blitTurned(birdColors[g.Look.Bird]+"bird-"+wing+"flap", birdX, math.Round(y), angle, sdl.FLIP_NONE)

	if g.State != Ready {
		drawScore(g.Score)
	}
	if g.State == GameOver {
		blitMiddle("gameover", overY)
	}
}

// drawScore draws the score, centred at the top of the screen.
func drawScore(n int) {
	digits := strconv.Itoa(n)
	total := 0.0
	for _, d := range digits {
		w, _ := app.Screen.Size(string(d))
		total += w
	}
	x := (worldW - total) / 2
	for _, d := range digits {
		app.Screen.Blit(string(d), x, scoreY)
		w, _ := app.Screen.Size(string(d))
		x += w
	}
}

// drawPaused dims the game and writes PAUSED over it, in SDL's built-in font as
// the pictures have no letters.
func drawPaused() {
	const (
		text  = "PAUSED"
		scale = 5
		size  = 8 * scale // of a character
		x     = (worldW - len(text)*size) / 2 / scale
		y     = overY / scale // above the bird, most of the time
	)
	app.Screen.FillRectAlpha(0, 0, worldW, worldH, 0, 0, 0, 110)
	r := app.Renderer()
	r.SetScale(scale, scale)
	r.SetDrawColor(255, 255, 255, 255)
	r.DebugText(float32(x), float32(y), text)
	r.SetScale(1, 1)
}
