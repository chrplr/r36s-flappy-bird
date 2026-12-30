// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
)

const dt60 = 1.0 / 60

func newTestGame(seed uint64) *Game {
	return NewGame(defaultGap, defaultSpeed, rand.New(rand.NewPCG(seed, 0)))
}

func find(events []Event, kind EventKind) *Event {
	for i := range events {
		if events[i].Kind == kind {
			return &events[i]
		}
	}
	return nil
}

func TestReadyWaitsForAPress(t *testing.T) {
	g := newTestGame(1)
	for range 600 {
		if ev := g.Step(dt60, false); ev != nil || g.State != Ready || g.Y != birdY0 {
			t.Fatalf("Ready changed by itself: %v %+v", ev, g)
		}
	}
	if ev := g.Step(dt60, true); find(ev, EvGameStart) == nil || g.State != Playing || g.Number != 1 {
		t.Fatalf("the press did not start the game: %v", ev)
	}
	if g.Y >= birdY0 {
		t.Error("the first press does not lift the bird")
	}
}

// The highest point of a flap is v²/2g above its start.
func TestFlapHeight(t *testing.T) {
	g := newTestGame(1)
	g.Step(dt60, true)
	top := g.Y
	for g.V < 0 {
		g.Step(dt60, false)
		top = min(top, g.Y)
	}
	if want := flapV * flapV / (2 * gravity); math.Abs(birdY0-top-want) > 0.2 {
		t.Errorf("flap of %.2f px, want %.2f", birdY0-top, want)
	}
}

func TestSameTrajectoryAtAnyRefreshRate(t *testing.T) {
	at := func(hz int) (float64, float64) {
		g := newTestGame(1)
		for f := range hz * 7 / 10 {
			g.Step(1/float64(hz), f == 0 || f == hz/2)
		}
		return g.Y, g.Scroll
	}
	y60, s60 := at(60)
	for _, hz := range []int{120, 240} {
		if y, s := at(hz); math.Abs(y-y60) > 1e-6 || math.Abs(s-s60) > 1e-6 {
			t.Errorf("%d Hz: y %.4f scroll %.4f; 60 Hz: %.4f %.4f", hz, y, s, y60, s60)
		}
	}
}

func TestMaxFall(t *testing.T) {
	g := newTestGame(1)
	g.fall(10)
	if g.V != maxFall {
		t.Errorf("speed %.1f, want %.1f", g.V, maxFall)
	}
}

func TestHit(t *testing.T) {
	for _, c := range []struct {
		name  string
		pipeX float64
		y     float64
		want  string
	}{
		{"in the gap", birdX, 150, ""},
		{"upper pipe", birdX, 90, "pipe"},
		{"lower pipe", birdX, 185, "pipe"},
		{"above the screen", birdX, -birdH, "pipe"},
		{"before the pipe", birdX + birdW, 90, ""},
		{"after the pipe", birdX - pipeW, 90, ""},
		{"ground", 250, groundY - birdH, "ground"},
	} {
		g := newTestGame(1)
		g.Y = c.y
		g.Pipes = []Pipe{{X: c.pipeX, GapTop: 100, Gap: defaultGap}}
		if got := g.hit(); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCeiling(t *testing.T) {
	g := newTestGame(1)
	for range 150 { // less than it takes to reach the first pipe
		g.Step(dt60, true)
	}
	if g.State != Playing || g.Y < -birdH {
		t.Errorf("state %v y %.1f", g.State, g.Y)
	}
}

func TestCrashLockout(t *testing.T) {
	g := newTestGame(1)
	g.Step(dt60, true)
	var crash *Event
	for crash == nil {
		crash = find(g.Step(dt60, false), EvCrash)
	}
	if crash.Hit != "ground" || g.State != GameOver || !reflect.DeepEqual(g.Scores, []int{0}) {
		t.Fatalf("%+v %+v", crash, g)
	}
	for range 55 {
		if g.PressOutcome() != pressIgnored {
			t.Fatal("a press during the lockout is not ignored")
		}
		g.Step(dt60, true)
	}
	if g.State != GameOver {
		t.Fatal("a press during the lockout left the game over screen")
	}
	for range 10 {
		g.Step(dt60, false)
	}
	if ev := g.Step(dt60, true); find(ev, EvReady) == nil || g.State != Ready || g.Score != 0 {
		t.Fatalf("no restart after the lockout: %v", ev)
	}
}

func TestPipeCrashFallsToTheGround(t *testing.T) {
	g := newTestGame(1)
	g.Step(dt60, true)
	g.Y = 90
	g.Pipes = []Pipe{{X: birdX, GapTop: 200, Gap: defaultGap}}
	if ev := g.Step(dt60, false); find(ev, EvCrash) == nil || g.State != Falling {
		t.Fatalf("no crash: %v", ev)
	}
	for range 300 {
		g.Step(dt60, false)
	}
	if g.State != GameOver || g.Y != groundY-birdH || len(g.Scores) != 1 {
		t.Errorf("%+v", g)
	}
}

// playBot plays until n games are over and returns every event. The first game
// starts at its firstPipe'th pipe.
func playBot(t *testing.T, seed uint64, n, firstPipe int) (*Game, []Event) {
	t.Helper()
	g := newTestGame(seed)
	g.pipeCount = firstPipe
	var all []Event
	for range 60 * 60 * n {
		all = append(all, g.Step(dt60, autoplay(g))...)
		if len(g.Scores) == n {
			return g, all
		}
	}
	t.Fatalf("seed %d: %d games over", seed, len(g.Scores))
	return nil, nil
}

// The bot reaches its score in most games, at the easiest and at the hardest, and
// each pipe gives one point.
func TestBot(t *testing.T) {
	const seeds = 50
	for _, firstPipe := range []int{0, easyPipes} {
		full := 0
		for seed := range uint64(seeds) {
			g, events := playBot(t, seed, 1, firstPipe)
			points := 0
			for _, e := range events {
				if e.Kind == EvPoint {
					points++
				}
			}
			if points != g.Scores[0] {
				t.Errorf("seed %d: %d points, score %d", seed, points, g.Scores[0])
			}
			if points == autoplayPoints {
				full++
			}
		}
		t.Logf("from pipe %d, the bot reached %d points in %d games of %d", firstPipe, autoplayPoints, full, seeds)
		if full < seeds/2 {
			t.Errorf("from pipe %d, the bot reached %d points in only %d games of %d", firstPipe, autoplayPoints, full, seeds)
		}
	}
}

// The pipes that the game adds start far apart with high gaps, get harder one by
// one, and start again with the next game.
func TestDifficulty(t *testing.T) {
	// The values given in README.md.
	for _, c := range []struct {
		n            int
		gap, spacing float64
	}{{0, 150, 240}, {30, 100, 144}, {100, 100, 144}} {
		if gap, spacing := newTestGame(1).difficulty(c.n); gap != c.gap || spacing != c.spacing {
			t.Errorf("pipe %d: gap %g, spacing %g, want %g, %g", c.n, gap, spacing, c.gap, c.spacing)
		}
	}
	for _, final := range []float64{minGap, defaultGap, maxGap} {
		g := NewGame(final, defaultSpeed, rand.New(rand.NewPCG(1, 0)))
		for range 2 { // games
			var pipes []Pipe
			var at []float64 // scroll at which each pipe is at the right edge
			for len(pipes) < easyPipes+3 {
				if ev := g.scroll(dt60); find(ev, EvPipe) != nil {
					p := g.Pipes[len(g.Pipes)-1]
					pipes, at = append(pipes, p), append(at, g.Scroll+p.X)
				}
			}
			for i, p := range pipes {
				ease := max(0, 1-float64(i)/easyPipes)
				if want := min(final+easyGap*ease, maxGap); math.Abs(p.Gap-want) > 1e-9 {
					t.Errorf("pipe %d: gap %.2f, want %.2f", i, p.Gap, want)
				}
				if p.GapTop < groundY*0.2 || p.GapTop+p.Gap > groundY*0.8+1e-9 {
					t.Errorf("pipe %d: gap from %.1f to %.1f", i, p.GapTop, p.GapTop+p.Gap)
				}
				if i+1 < len(at) {
					if d, want := at[i+1]-at[i], pipeSpacing+easySpacing*ease; math.Abs(d-want) > 1e-6 {
						t.Errorf("pipe %d: next one after %.2f px, want %.2f", i, d, want)
					}
				}
			}
			g.ready()
		}
	}
}

func TestSeed(t *testing.T) {
	_, a := playBot(t, 7, 3, 0)
	_, b := playBot(t, 7, 3, 0)
	_, c := playBot(t, 8, 3, 0)
	if !reflect.DeepEqual(a, b) {
		t.Error("the same seed gives two different runs")
	}
	if reflect.DeepEqual(a, c) {
		t.Error("two seeds give the same run")
	}
}

// autoplayPoints is the score at which autoplay lets the bird fall, so that a
// test goes through every state of the game.
const autoplayPoints = 5

// autoplay decides whether to press in the next frame.
func autoplay(g *Game) bool {
	switch g.State {
	case Ready:
		return g.Clock >= 1
	case GameOver:
		return g.PressOutcome() == pressRestart
	case Playing:
		if g.Score >= autoplayPoints {
			return false
		}
		floor := birdY0 + birdH + 20 // before the first pipe
		for _, p := range g.Pipes {
			if p.X+pipeW > birdX {
				floor = p.GapTop + p.Gap - 10
				break
			}
		}
		return g.Y+birdH > floor
	}
	return false
}
