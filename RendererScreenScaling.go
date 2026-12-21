package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

var virtualScreen rl.RenderTexture2D

// set the virtual screen size to the current window size.
func InitVirtualScreen(virtualScreenX, virtualScreenY int) {
	virtualScreen = rl.LoadRenderTexture(int32(virtualScreenX), int32(virtualScreenY))
}

// creates the virtual screen to the correct size to render the game in.
func BeginVirtualScreen() {
	if virtualScreen.Texture.ID == 0 {  // stop program if window size not provided.
		panic("Virtual screen not Initialized. Is Virtual Screen Initialized?")
	}
	rl.BeginTextureMode(virtualScreen)
}

func EndVirtualScreen() {
	rl.EndTextureMode()

	// get the virtual screen resolution.
	virtualWidth, virtualHeight := float32(virtualScreen.Texture.Width), float32(virtualScreen.Texture.Height)
	// get window size
	screenWidth, screenHeight := float32(rl.GetRenderWidth()), float32(rl.GetRenderHeight())

	// scaling factor for screen size compared to virtual screen.
	scale := min(screenWidth/virtualWidth, screenHeight/virtualHeight)

	// calculate position of the virtual screen with in the window.
	offsetX, offsetY := (screenWidth - virtualWidth*scale)/2 , (screenHeight - virtualHeight*scale)/2  

	// create the virtual window for rendering.
	src := rl.Rectangle{Width: virtualWidth, Height: -virtualHeight}
	dst := rl.Rectangle{X: offsetX, Y: offsetY, Width: virtualWidth * scale, Height: virtualHeight * scale}
	rl.DrawTexturePro(
		virtualScreen.Texture,
		src,
		dst,
		rl.Vector2{},
		0,
		rl.White,
	)
}

func GetVirtualMousePosition() rl.Vector2 {
	virtualWidth, virtualHeight := float32(virtualScreen.Texture.Width), float32(virtualScreen.Texture.Height)
	screenWidth, screenHeight := float32(rl.GetRenderWidth()), float32(rl.GetRenderHeight())

	scale := min(screenWidth/virtualWidth, screenHeight/virtualHeight)

	offsetX, offsetY := (screenWidth - virtualWidth*scale)/2 , (screenHeight - virtualHeight*scale)/2  

	mouse := rl.GetMousePosition()

	mousePosition := rl.Vector2{X: (mouse.X - offsetX)/scale, Y: (mouse.Y - offsetY)/scale}

	return mousePosition.Clamp(
		rl.NewVector2(0,0),
		rl.NewVector2(virtualWidth, virtualHeight),
	)
}