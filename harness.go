// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

// Glue between the game and the pgzgo harness: the embedded assets and the
// controls.

import (
	"embed"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/chrplr/pgzgo"
)

//go:embed images
var imagesFS embed.FS

//go:embed sounds
var soundsFS embed.FS

// app is the running harness; the functions below read its per-frame snapshots.
var app *pgzgo.App

// upHeld is the state of the D-pad's Up in the previous frame.
var upHeld bool

// flapPressed reports a new press of any control that flaps. It must be called
// once in every frame.
func flapPressed() bool {
	up := app.Gamepad.Up()
	pressed := up && !upHeld // pgzgo has no "pressed" query for the D-pad
	upHeld = up
	if app.Gamepad.Button0Pressed() || app.Gamepad.Button1Pressed() {
		pressed = true
	}
	for _, key := range []sdl.Scancode{sdl.SCANCODE_SPACE, sdl.SCANCODE_UP, sdl.SCANCODE_RETURN} {
		if app.Keyboard.Pressed(key) {
			pressed = true
		}
	}
	return pressed
}

// startPressed reports a new press of Start; P stands in for it on a PC.
func startPressed() bool {
	return app.Gamepad.StartPressed() || app.Keyboard.Pressed(sdl.SCANCODE_P)
}

func quitHeld() bool { return app.Gamepad.Start() && app.Gamepad.Select() }

// r36sMapping names the raw buttons and axes of the R36S's built-in controls.
// The GUID is a placeholder: pgzgo applies the mapping to whatever joystick is
// present. The numbers are those of ArkOS's "GO-Super Gamepad". The game uses
// only a, b, dpup, back and start.
const r36sMapping = "00000000000000000000000000000000,R36S," +
	"a:b1,b:b0,x:b2,y:b3," +
	"leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7," +
	"dpup:b8,dpdown:b9,dpleft:b10,dpright:b11," +
	"back:b12,start:b13,leftstick:b14,rightstick:b15," +
	"leftx:a0,lefty:a1,rightx:a2,righty:a3,"
