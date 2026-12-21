package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Data and functions to create maps for the game.
type Background struct {
	X float32
	Y float32
	Width float32
	Height float32
	colour rl.Color
} 

var background []Background = []Background{
	{X: 0, Y: 0, Width: 500, Height: 500, colour: rl.Green},
	{X: 500, Y:0, Width: 500, Height: 500, colour: rl.Red},
	{X: 0, Y: 500, Width: 500, Height: 500, colour: rl.Brown},
	{X: 500, Y:500, Width: 500, Height: 500, colour: rl.Lime},
}

func SetBackground ([]Background){
	for _, i:= range background {
		rl.DrawRectangleRec(rl.NewRectangle(i.X, i.Y, i.Width, i.Height), i.colour)
	} 
}