// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import "math/rand/v2"

// game.go: the rules of the game. No SDL, no clock and no files here: a game
// is a function of its seed, of the frame durations and of the frames at which
// the player flaps.

// The world is the R36S screen, one pixel of the pictures to a pixel: the origin
// at the top left, y downwards. The original world is 288 × 512; this one is
// wider, so that pipes are seen from further away, and cuts 32 px of ground. The
// bird is where it would be with the original world in the middle. The speeds are those of the usual clones, which run
// at 30 frames per second, converted to seconds.
const (
	worldW  = 640.0
	worldH  = 480.0
	groundY = 404.0

	birdX = (worldW-288)/2 + 57 // left edge
	birdW = 34.0
	birdH = 24.0
	// birdInset makes the box tested for collisions smaller than the sprite,
	// whose corners are transparent.
	birdInset = 2.0
	birdY0    = (512 - birdH) / 2 // top edge, before the game starts

	pipeW       = 52.0
	pipeSpacing = 144.0 // from one pipe to the next, left edge to left edge

	// A game starts easier: its first pipe has a gap higher by easyGap and is
	// followed by a space wider by easySpacing. Both extras shrink with each
	// pipe, down to none from pipe number easyPipes (counted from 0) on.
	easyGap     = 80.0
	easySpacing = 96.0
	easyPipes   = 30

	gravity = 900.0  // px/s²
	flapV   = -270.0 // px/s
	maxFall = 300.0  // px/s

	// Presses are ignored for lockoutSec after a crash, so that one meant to
	// save the bird does not skip the score.
	lockoutSec = 1.0

	defaultGap   = 100.0 // px
	defaultSpeed = 120.0 // px/s
	minGap       = 60.0
	maxGap       = 200.0
	minSpeed     = 30.0
	maxSpeed     = 400.0
)

// State is a phase of the game.
type State int

const (
	Ready    State = iota // the bird hovers; a press starts the game
	Playing               // until the crash
	Falling               // the bird has hit a pipe and drops to the ground
	GameOver              // a press goes back to Ready
)

// EventKind is what happened in a frame.
type EventKind string

const (
	EvGameStart EventKind = "game_start"
	EvPipe      EventKind = "pipe"  // a pipe enters at the right edge
	EvPoint     EventKind = "point" // the bird passes the middle of a pipe
	EvCrash     EventKind = "crash"
	EvReady     EventKind = "ready"
)

// Event is something that happened in a frame.
type Event struct {
	Kind EventKind
	GapY float64 // EvPipe, EvPoint: the middle of the gap
	Hit  string  // EvCrash: "pipe" or "ground"
}

// The outcomes of a press.
const (
	pressStart   = "start"
	pressFlap    = "flap"
	pressRestart = "restart"
	pressIgnored = "ignored"
)

// Pipe is a pair of pipes, above and below a gap.
type Pipe struct {
	X      float64 // left edge
	GapTop float64
	Gap    float64 // height of the gap
	passed bool
}

// Look is the pictures of one game, drawn at random.
type Look struct {
	Bird  int // index in birdColors
	Night bool
	Red   bool // the pipes
}

// Game is the state of the game.
type Game struct {
	Gap   float64 // height of the gaps once the game is at its hardest
	Speed float64

	State  State
	Number int // the current game, from 1; 0 before the first
	Score  int
	Scores []int // of the games that ended in a crash
	Y, V   float64
	Pipes  []Pipe
	Scroll float64 // distance travelled by the ground
	Look   Look
	Clock  float64 // seconds since the state was entered

	sinceCrash float64
	nextPipe   float64 // distance to scroll until the next pipe
	pipeCount  int     // pipes added since the start of the current game
	rng        *rand.Rand
}

// NewGame returns a game in the Ready state.
func NewGame(gap, speed float64, rng *rand.Rand) *Game {
	g := &Game{Gap: gap, Speed: speed, rng: rng}
	g.ready()
	return g
}

func (g *Game) enter(s State) { g.State, g.Clock = s, 0 }

func (g *Game) ready() {
	g.enter(Ready)
	g.Score = 0
	g.Y, g.V = birdY0, 0
	g.Pipes = g.Pipes[:0]
	g.pipeCount = 0
	g.nextPipe = 0 // the first pipe enters at once: it has further to go
	g.Look = Look{Bird: g.rng.IntN(len(birdColors)), Night: g.rng.IntN(2) == 1, Red: g.rng.IntN(2) == 1}
}

// PressOutcome is what a press would do in the next Step.
func (g *Game) PressOutcome() string {
	switch {
	case g.State == Ready:
		return pressStart
	case g.State == Playing:
		return pressFlap
	case g.State == GameOver && g.sinceCrash >= lockoutSec:
		return pressRestart
	}
	return pressIgnored
}

// Step advances the game by one frame of dt seconds, at the start of which the
// player pressed or not, and returns what happened.
func (g *Game) Step(dt float64, press bool) []Event {
	var events []Event
	if press {
		switch g.PressOutcome() {
		case pressStart:
			g.Number++
			g.enter(Playing)
			g.V = flapV
			events = append(events, Event{Kind: EvGameStart})
		case pressFlap:
			g.V = flapV
		case pressRestart:
			g.ready()
			events = append(events, Event{Kind: EvReady})
		}
	}
	g.Clock += dt
	g.sinceCrash += dt

	switch g.State {
	case Ready:
		g.Scroll += g.Speed * dt
	case Playing:
		g.fall(dt)
		if g.Y < -birdH { // no higher than just out of sight
			g.Y, g.V = -birdH, 0
		}
		events = append(events, g.scroll(dt)...)
		if hit := g.hit(); hit != "" {
			events = append(events, Event{Kind: EvCrash, Hit: hit})
			g.Scores = append(g.Scores, g.Score)
			g.sinceCrash = 0
			if hit == "ground" {
				g.Y = groundY - birdH
				g.enter(GameOver)
			} else {
				g.V = max(g.V, 0)
				g.enter(Falling)
			}
			break
		}
		for i := range g.Pipes {
			p := &g.Pipes[i]
			if !p.passed && p.X+pipeW/2 <= birdX+birdW/2 {
				p.passed = true
				g.Score++
				events = append(events, Event{Kind: EvPoint, GapY: p.GapTop + p.Gap/2})
			}
		}
	case Falling:
		g.fall(dt)
		if g.Y+birdH >= groundY {
			g.Y = groundY - birdH
			g.enter(GameOver)
		}
	}
	return events
}

// fall moves the bird for dt seconds: a constant acceleration until maxFall,
// integrated exactly, so that the trajectory does not depend on the refresh
// rate.
func (g *Game) fall(dt float64) {
	t := min(dt, max(0, (maxFall-g.V)/gravity)) // still accelerating
	g.Y += g.V*t + gravity*t*t/2
	g.V += gravity * t
	g.Y += g.V * (dt - t)
}

// scroll moves the pipes, removes those out of sight and adds the next one.
func (g *Game) scroll(dt float64) []Event {
	d := g.Speed * dt
	g.Scroll += d
	for i := range g.Pipes {
		g.Pipes[i].X -= d
	}
	for len(g.Pipes) > 0 && g.Pipes[0].X+pipeW < 0 {
		g.Pipes = g.Pipes[1:]
	}
	g.nextPipe -= d
	if g.nextPipe > 0 {
		return nil
	}
	gap, spacing := g.difficulty(g.pipeCount)
	g.pipeCount++
	p := Pipe{
		X:      worldW + g.nextPipe,
		GapTop: groundY*0.2 + g.rng.Float64()*(groundY*0.6-gap),
		Gap:    gap,
	}
	g.nextPipe += spacing
	g.Pipes = append(g.Pipes, p)
	return []Event{{Kind: EvPipe, GapY: p.GapTop + p.Gap/2}}
}

// difficulty is the height of the gap of the nth pipe of a game, from 0, and the
// distance from it to the next one.
func (g *Game) difficulty(n int) (gap, spacing float64) {
	ease := max(0, 1-float64(n)/easyPipes)
	return min(g.Gap+easyGap*ease, maxGap), pipeSpacing + easySpacing*ease
}

// hit is what the bird touches: "pipe", "ground" or "". The upper pipe has no
// top: the bird cannot fly over it.
func (g *Game) hit() string {
	if g.Y+birdH >= groundY {
		return "ground"
	}
	left, right := birdX+birdInset, birdX+birdW-birdInset
	top, bottom := g.Y+birdInset, g.Y+birdH-birdInset
	for _, p := range g.Pipes {
		if right > p.X && left < p.X+pipeW && (top < p.GapTop || bottom > p.GapTop+p.Gap) {
			return "pipe"
		}
	}
	return ""
}
