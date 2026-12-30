// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

// Command r36s-flappy-bird is Flappy Bird for the R36S handheld: each press makes
// the bird flap, and the player steers it through the gaps between pipes.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/chrplr/pgzgo"
)

var (
	game   *Game
	paused bool

	period    float64 // seconds between two refreshes of the screen; 0: no vsync
	lastFrame time.Time

	terminated atomic.Bool // set when the system asks the program to stop
)

// maxStep is the longest time, in seconds, that the game advances in a frame:
// after a longer interruption it goes on from where it was.
const maxStep = 0.05

// stepTime is how long the game advances in a frame that comes elapsed seconds
// after the previous one. With vsync it is a whole number of refreshes: the
// measured time varies a little from frame to frame, which would show as an
// uneven scrolling.
func stepTime(elapsed, period float64) float64 {
	if period > 0 {
		elapsed = max(1, math.Round(elapsed/period)) * period
	}
	return min(elapsed, maxStep)
}

// frame runs one frame. pgzgo's fixed 16 ms update is not used: it falls out of
// step with a 60 Hz screen, and the rules do not depend on the frame duration.
func frame() {
	now := time.Now()
	dt := stepTime(now.Sub(lastFrame).Seconds(), period)
	lastFrame = now

	if terminated.Load() || quitHeld() {
		app.Quit()
		return
	}

	// Read in every frame, so that a press during the pause is not kept for later.
	flap, start := flapPressed(), startPressed()
	if start {
		if game.State == Playing || game.State == Falling {
			paused = !paused
		} else {
			flap = true // Start also begins a game
		}
	}
	if !paused {
		flapped := flap && (game.State == Ready || game.State == Playing)
		events := game.Step(dt, flap)
		playSounds(flapped, events)
	}

	drawGame(game)
	if paused {
		drawPaused()
	}
	logFrameRate()
}

// playSounds plays the sounds of a frame.
func playSounds(flapped bool, events []Event) {
	if flapped {
		app.Audio.Play("wing")
	}
	for _, e := range events {
		switch e.Kind {
		case EvPoint:
			app.Audio.Play("point")
		case EvReady:
			app.Audio.Play("swoosh")
		case EvCrash:
			app.Audio.Play("hit")
			if e.Hit == "pipe" {
				app.Audio.Play("die")
			}
		}
	}
}

var (
	rateStart  time.Time
	rateFrames int
)

// logFrameRate reports the measured drawing rate every 10 seconds.
func logFrameRate() {
	if rateStart.IsZero() {
		rateStart = time.Now()
		return
	}
	rateFrames++
	if d := time.Since(rateStart); d >= 10*time.Second {
		log.Printf("%.1f frames/s over %.0f s", float64(rateFrames)/d.Seconds(), d.Seconds())
		rateStart, rateFrames = time.Now(), 0
	}
}

// setupDisplay fits the game to the screen and finds the refresh period.
func setupDisplay(r *sdl.Renderer) {
	if err := r.SetLogicalPresentation(worldW, worldH, sdl.LOGICAL_PRESENTATION_LETTERBOX); err != nil {
		log.Printf("cannot scale the display: %v", err)
	}
	sdl.HideCursor()

	period = 0
	if err := r.SetVSync(1); err != nil {
		log.Printf("no vsync: %v", err)
		return
	}
	hz := 60.0
	display := sdl.GetPrimaryDisplay()
	if w, err := r.Window(); err == nil {
		display = sdl.GetDisplayForWindow(w)
	}
	mode, err := display.CurrentDisplayMode()
	if err == nil && mode.RefreshRate >= 30 && mode.RefreshRate <= 500 {
		hz = float64(mode.RefreshRate)
	} else {
		log.Print("refresh rate unknown, assuming 60 Hz")
	}
	period = 1 / hz
	log.Printf("screen refreshed at %.2f Hz", hz)
}

// logSystem records what the device offers: the log is the only diagnostic
// available when the game is started from the handheld's menu.
func logSystem(r *sdl.Renderer) {
	name, _ := r.Name()
	log.Printf("video %s, renderer %s, audio %s, %d sounds",
		sdl.GetCurrentVideoDriver(), name, sdl.GetCurrentAudioDriver(), app.Audio.SoundCount())

	ids, err := sdl.GetJoysticks()
	if err != nil {
		log.Printf("cannot list joysticks: %v", err)
	}
	for _, id := range ids {
		// go-sdl3's GUID methods panic; the mapping starts with the GUID anyway.
		name, _ := id.JoystickNameForID()
		log.Printf("joystick %q, mapping %q", name, id.GamepadMapping())
	}
	if !app.Gamepad.Connected() {
		log.Print("no usable gamepad: keyboard only")
	}
}

// config is the harness configuration, on a PC or on the handheld.
func config() pgzgo.Config {
	no := false
	return pgzgo.Config{
		Title:       "Flappy Bird",
		Width:       worldW,
		Height:      worldH,
		Images:      imagesFS,
		Audio:       soundsFS,
		QuitOnStart: &no, // Start pauses; Start+Select quits
	}
}

// setup prepares everything the loop needs. The test uses it too, so that it
// covers what runs on the device.
func setup(a *pgzgo.App, gap, speed float64, rng *rand.Rand) {
	app = a
	setupDisplay(a.Renderer())
	logSystem(a.Renderer())
	loadImages()
	game = NewGame(gap, speed, rng)
	paused = false
	lastFrame = time.Now()
}

func main() {
	r36s := flag.Bool("r36s", false, "run on the handheld: fullscreen, with -mapping applied to its controls")
	mapping := flag.String("mapping", r36sMapping, "SDL gamepad mapping used with -r36s")
	gap := flag.Float64("gap", defaultGap, fmt.Sprintf("height of the gap in a pipe (%g-%g), in pixels, once the game is at its hardest", minGap, maxGap))
	speed := flag.Float64("speed", defaultSpeed, fmt.Sprintf("scrolling speed (%g-%g), in pixels per second", minSpeed, maxSpeed))
	flag.Parse()
	log.SetOutput(os.Stdout)
	switch {
	case !(*gap >= minGap && *gap <= maxGap): // NaN too
		log.Fatalf("-gap=%g out of range (%g-%g)", *gap, minGap, maxGap)
	case !(*speed >= minSpeed && *speed <= maxSpeed):
		log.Fatalf("-speed=%g out of range (%g-%g)", *speed, minSpeed, maxSpeed)
	}
	launched := time.Now()

	// go-sdl3 intercepts these signals to remove its temporary files, without
	// exiting, so the game has to stop itself.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-signals
		terminated.Store(true)
	}()

	cfg := config()
	if *r36s {
		cfg.Fullscreen = true
		cfg.OpenGLES = true // the only OpenGL its driver has
		cfg.GamepadMapping = *mapping
	}
	a, err := pgzgo.New(cfg)
	if err != nil {
		log.Fatalf("cannot start: %v", err)
	}
	defer a.Close()

	setup(a, *gap, *speed, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	log.Printf("loaded in %.1f s", time.Since(launched).Seconds())

	a.Loop(nil, func(*pgzgo.App) { frame() })
	log.Printf("scores: %v", game.Scores)
}
