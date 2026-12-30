# Flappy Bird for the R36S

A version of [flappy-bird-go](https://github.com/chrplr/flappy-bird-go) for the R36S
handheld running ArkOS: steer the bird through the gaps between the pipes.

SDL, images and sounds are all inside the program, so nothing needs to be installed
on the device.

## Status

Works on an R36S running ArkOS. One session of 11 minutes on 2026-12-30, measured from
the game's own log: 1.0 s to load, then 59.3 to 59.9 frames per second (66 averages
over 10 seconds each), on a screen refreshed at 59.94 Hz.

## Controls

| Action | R36S | Keyboard (PC testing) |
|--------|------|-----------------------|
| Flap   | A, B or D-pad up | Space, Up or Enter |
| Begin a game, or go on after a crash | A, B, D-pad up or Start | Space, Up, Enter or P |
| Pause / resume | Start | P |
| Quit   | Start + Select | Esc |

Presses are ignored for 1 s after a crash.

## Install

1. Download `flappybird-r36s.zip` from the
   [latest release](https://github.com/chrplr/r36s-flappy-bird/releases/latest).
2. Insert the SD card in a PC and unzip the file into the `ports` folder of the
   EASYROMS partition.

The card should then contain:

```
ports/FlappyBird.sh
ports/flappybird/flappybird
```

Eject the card properly, put it back in the R36S and look for FlappyBird under "Ports".

## Difficulty

Each game starts easy and gets harder with each pipe, up to the 31st:

| | First pipe | From the 31st on |
|---|---|---|
| Height of the gap | 180 px | 100 px |
| Distance to the next pipe | 240 px | 144 px |

The speed does not change. `easyGap`, `easySpacing` and `easyPipes` in `game.go` set
this progression.

To change the difficulty without rebuilding, add `-gap` (60 to 200 pixels, 100 by
default: the final height; the first gap is 80 pixels higher, up to 200) or `-speed` (30 to 400
pixels per second, 120 by default) after `-r36s` in
`FlappyBird.sh`.

## Troubleshooting

Each run writes `ports/flappybird/log.txt`: display, refresh rate, sound and joystick
found, loading time, frames per second every 10 seconds, and the scores.

- **Buttons do the wrong thing, or nothing.** Run
  [r36s-go-sdl3-demo-app](https://github.com/chrplr/r36s-go-sdl3-demo-app), which shows
  the number of each button you press, and compare with `r36sMapping` in `harness.go`.
  To try other numbers without rebuilding, add `-mapping '...'` after `-r36s` in
  `FlappyBird.sh`.
- **No picture.** Try `SDL_KMSDRM_DEVICE_INDEX=1` in `FlappyBird.sh`.

## Development

Building needs Go 1.26.5 or later, `make` and `zip`.

- `make package` builds `dist/flappybird-r36s.zip`.
- `make install EASYROMS=/media/you/EASYROMS` builds and copies to the SD card.
- `go run .` opens a 640×480 window on a PC.
- `make test` checks the rules, then plays through the game offscreen with a simulated
  R36S joystick. Set `SHOTS=/some/folder` to save screenshots.

`game.go` has the rules, without display or clock; `view.go` draws them; `main.go` runs
the loop.

Differences from flappy-bird-go:

- Everything for experiments is gone: triggers, photodiode, response devices, data
  files, subject IDs, timed runs, instructions.
- The game fills the 640×480 screen at one pixel per picture pixel, instead of a
  288×512 portrait. Pipes are seen from further away, the first one arrives about half a
  second later, and the ground is 32 pixels shorter. The physics is unchanged.
- A game starts with higher gaps, further apart, and reaches those of flappy-bird-go at
  the 31st pipe (with the default `-gap`).
- Start pauses.
- After a late frame the game catches up instead of slowing down.

## Licence

Copyright (C) 2026 Christophe Pallier. The source code is licensed under the
[Apache License, Version 2.0](LICENSE). The pictures and sounds, by Samuel Custodio, are
from [flappy-bird-assets](https://github.com/samuelcust/flappy-bird-assets), under the
[MIT licence](LICENSE-assets). See [NOTICE](NOTICE). The licences of SDL and of
the other software inside the program are in [LICENSES-third-party](LICENSES-third-party).
