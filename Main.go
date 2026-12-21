package main

import rl "github.com/gen2brain/raylib-go/raylib"

var Ang float32 = 0

func main() {
	// the main loop of the game
	rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.InitWindow(1920,1080, "Driving Game")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	screen := rl.Vector2{X:1920, Y:1080}
	InitVirtualScreen(1920,1080)

	Rect := rl.NewRectangle(800, 600, 40, 80)

	for !rl.WindowShouldClose() {
		Drive(&Rect)

		carPos := rl.NewVector2(Rect.X+(Rect.Width/2), Rect.Y+(Rect.Height/2))
		cameraOffset := rl.NewVector2(screen.X/2, screen.Y/2)
		camera := rl.Camera2D{
			Target: carPos,
			Offset: cameraOffset,
			Rotation: Ang,
			Zoom: 1.3,
		}

		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		BeginVirtualScreen()
		rl.ClearBackground(rl.White)

		rl.BeginMode2D(camera)
		SetBackground(background)

		rl.DrawRectanglePro(Rect, rl.Vector2{X: Rect.Width/2, Y: Rect.Height/2},0, rl.Blue)

		if Ang > 360 {
			Ang = 0
		}
		Ang ++
		rl.EndMode2D()

		EndVirtualScreen()
		rl.EndDrawing()
	}
}