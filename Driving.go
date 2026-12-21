package main

import rl "github.com/gen2brain/raylib-go/raylib"

// this file will contain the driving logic and maybe friction IDK MAN.
func Drive(rect *rl.Rectangle){
	if rl.IsKeyDown(rl.KeyW) {
		rect.Y -= 10
	}else if rl.IsKeyDown(rl.KeyS) {
		rect.Y += 10
	}

	if rl.IsKeyDown(rl.KeyA) {
		rect.X -= 10
	}else if rl.IsKeyDown(rl.KeyD) {
		rect.X += 10
	}
}