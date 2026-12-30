// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/chrplr/pgzgo"
)

func TestStepTime(t *testing.T) {
	const p = 1.0 / 60
	for _, c := range []struct{ elapsed, period, want float64 }{
		{0.0160, p, p}, {0.0172, p, p}, {0.001, p, p}, // jitter
		{0.0333, p, 2 * p},             // a late frame
		{0.0208, 1.0 / 144, 3.0 / 144}, // a fast screen
		{3, p, maxStep}, {3, 0, maxStep},
		{0.0161, 0, 0.0161}, // no vsync
	} {
		if got := stepTime(c.elapsed, c.period); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("stepTime(%g, %g) = %g, want %g", c.elapsed, c.period, got, c.want)
		}
	}
}

// TestPlaythrough drives the real game loop with a virtual joystick that has the
// R36S's raw button numbers. Run it with "make test", which selects SDL's
// offscreen drivers. Set SHOTS to a directory to save screenshots there.
func TestPlaythrough(t *testing.T) {
	if os.Getenv("SDL_VIDEO_DRIVER") != "offscreen" {
		t.Skip("run with make test")
	}
	// Unlock at the end: a goroutine that ends locked takes its thread with it,
	// which crashes now that SDL has been unloaded.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cfg := config()
	cfg.OpenGLES = true // not fullscreen: the offscreen display is 1024x768
	a, err := pgzgo.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id, err := sdl.AttachVirtualJoystick(&sdl.VirtualJoystickDesc{
		Version: 136, // sizeof(SDL_VirtualJoystickDesc) on 64-bit, as SDL_INIT_INTERFACE sets
		Type:    sdl.JOYSTICK_TYPE_UNKNOWN, Naxes: 4, Nbuttons: 17, Name: "R36S test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := id.SetGamepadMapping(r36sMapping); err != nil {
		t.Fatal(err)
	}
	setup(a, 160, defaultSpeed, rand.New(rand.NewPCG(3, 0)))
	if n := a.Audio.SoundCount(); n != 5 {
		t.Errorf("%d sounds loaded, want 5", n)
	}
	for _, e := range must(imagesFS.ReadDir("images")) {
		name := e.Name()[:len(e.Name())-len(".png")]
		if a.Screen.Texture(name) == nil {
			t.Errorf("picture %s not loaded", name)
		}
	}
	stick, err := id.OpenJoystick()
	if err != nil {
		t.Fatal(err)
	}
	defer stick.Close()
	button := func(n int32, down bool) {
		if err := stick.SetVirtualButton(n, down); err != nil {
			t.Error(err)
		}
	}
	shoot := func(name string) {
		dir := os.Getenv("SHOTS")
		if dir == "" {
			return
		}
		s, err := a.Renderer().ReadPixels(nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer s.Destroy()
		if err := s.SaveBMP(filepath.Join(dir, name+".bmp")); err != nil {
			t.Error(err)
		}
	}
	check := func(ok bool, what string) {
		t.Helper()
		if !ok {
			t.Errorf("frame %d: %s", a.Frame, what)
		}
	}

	const btnB, btnA, btnUp, btnSelect, btnStart = 0, 1, 8, 12, 13

	// Each step waits for a condition, then acts on it.
	var y float64
	playing := func() bool { return game.State == Playing }
	wait := func(n int) func() bool { return func() bool { n--; return n < 0 } }
	// tap presses a button for a few frames.
	held := map[int32]int{}
	tap := func(n int32) { button(n, true); held[n] = 3 }
	bot := false
	steps := []struct {
		when func() bool
		do   func()
	}{
		{wait(20), func() {
			check(app.Gamepad.Connected(), "no gamepad")
			check(game.State == Ready, "the game should wait for a press")
			shoot("ready")
			tap(btnStart)
		}},
		{wait(10), func() {
			check(playing() && !paused, "Start should begin the game, unpaused")
			tap(btnStart)
		}},
		{wait(10), func() {
			check(paused, "Start should pause")
			y = game.Y
			shoot("paused")
			tap(btnA)
		}},
		{wait(10), func() {
			check(paused && game.Y == y, "the game should stay paused")
			tap(btnStart)
		}},
		{wait(3), func() {
			check(!paused && game.V > flapV/2, "Start should resume, without a late flap")
			game.V = maxFall
			tap(btnB)
		}},
		{wait(3), func() { check(game.V < 0, "B should flap") }},
		{wait(8), func() { game.V = maxFall; tap(btnUp) }},
		{wait(3), func() { check(game.V < 0, "Up should flap") }},
		{wait(8), func() { game.V = maxFall; button(btnA, true) }},
		{wait(3), func() { check(game.V < 0, "A should flap") }},
		{wait(20), func() {
			check(game.V > 0, "holding A should flap only once")
			button(btnA, false)
			game.Y, game.V, bot = birdY0, 0, true
		}},
		{func() bool { return game.Score == 2 }, func() { shoot("play"); bot = false }},
		{func() bool { return game.State == GameOver }, func() {
			check(len(game.Scores) == 1 && game.Scores[0] >= 2, "a score should be recorded")
			tap(btnA)
		}},
		{wait(10), func() { check(game.State == GameOver, "a press just after the crash should be ignored") }},
		{wait(80), func() { game.Score = 1207; shootNext = "game_over" }},
		{wait(3), func() { tap(btnA) }},
		{wait(10), func() {
			check(game.State == Ready && game.Score == 0, "A should go back to Ready only")
			button(btnSelect, true)
		}},
		{wait(10), func() { button(btnStart, true) }}, // reached only if Select alone did not quit
	}
	next, idle := 0, 0
	a.Loop(nil, func(*pgzgo.App) {
		for n := range held {
			if held[n]--; held[n] == 0 {
				button(n, false)
				delete(held, n)
			}
		}
		if bot && len(held) == 0 && autoplay(game) {
			tap(btnA)
		}
		frame()
		if shootNext != "" {
			shoot(shootNext)
			shootNext = ""
		}
		if idle++; idle > 20*60 {
			t.Errorf("stuck at step %d of %d, state %v", next, len(steps), game.State)
			a.Quit()
			return
		}
		if next < len(steps) && steps[next].when() {
			steps[next].do()
			next, idle = next+1, 0
		}
	})
	if next != len(steps) {
		t.Errorf("quit after step %d of %d", next, len(steps))
	}
}

// shootNext names a screenshot to take after the next frame.
var shootNext string

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
