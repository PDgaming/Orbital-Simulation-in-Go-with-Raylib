package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Object struct {
	Name string

	Position rl.Vector3
	Radius   float32
	Color    rl.Color
	Trail    []rl.Vector3

	Mass         float32
	acceleration rl.Vector3
	velocity     rl.Vector3
}

func (o *Object) draw() {
	rl.DrawSphere(o.Position, o.Radius, o.Color)

	// Velocity arrow — white, fixed length in velocity direction
	velDir := rl.Vector3Normalize(o.velocity)
	velEnd := rl.Vector3Add(o.Position, rl.Vector3Scale(velDir, 3.0))
	rl.DrawLine3D(o.Position, velEnd, rl.White)
	rl.DrawSphere(velEnd, 0.15, rl.White)

	// Acceleration arrow — yellow, fixed length in acceleration direction
	accDir := rl.Vector3Normalize(o.acceleration)
	accEnd := rl.Vector3Add(o.Position, rl.Vector3Scale(accDir, 3.0))
	rl.DrawLine3D(o.Position, accEnd, rl.Yellow)
	rl.DrawSphere(accEnd, 0.1, rl.Yellow)
}

func (o *Object) DrawLabel(camera rl.Camera3D) {
	// Point slightly above the top of the sphere
	worldPos := rl.NewVector3(o.Position.X, o.Position.Y+o.Radius+1.0, o.Position.Z)
	screenPos := rl.GetWorldToScreen(worldPos, camera)

	// Only draw if the projected point is actually on screen
	screenW := float32(rl.GetScreenWidth())
	screenH := float32(rl.GetScreenHeight())
	if screenPos.X < 0 || screenPos.X > screenW || screenPos.Y < 0 || screenPos.Y > screenH {
		return
	}

	fontSize := int32(18)
	textW := rl.MeasureText(o.Name, fontSize)
	rl.DrawText(o.Name, int32(screenPos.X)-textW/2, int32(screenPos.Y), fontSize, o.Color)
}
