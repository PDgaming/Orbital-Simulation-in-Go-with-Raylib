package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const G = 6
const maxTrailPoints = 2000

var objects []Object

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable)

	rl.InitWindow(800, 450, "Basic Window")
	defer rl.CloseWindow()

	camera := rl.Camera3D{}
	camera.Position = rl.NewVector3(0, 100, 100)
	camera.Target = rl.NewVector3(0, 0, 0)
	camera.Up = rl.NewVector3(0, 1, 0)
	camera.Fovy = 60
	camera.Projection = rl.CameraPerspective

	yaw := float32(-0.785)
	pitch := float32(-0.463)
	moveSpeed := float32(100)
	mouseSensitivity := float32(0.003)

	rl.DisableCursor()

	rl.SetTargetFPS(60)

	objects = []Object{sun, mercury, venus, earth, mars, jupiter, saturn, uranus, neptune}

	trailTimer := float32(0)
	trailInverval := float32(0.05)

	for !rl.WindowShouldClose() {
		dt := float32(rl.GetFrameTime())
		if dt > 0.02 {
			dt = 0.02
		}

		if rl.IsKeyPressed(int32(rl.KeyQ)) {
			if rl.IsCursorHidden() {
				rl.EnableCursor()
			} else {
				rl.DisableCursor()
			}
		}

		if rl.IsCursorHidden() {
			mouseDelta := rl.GetMouseDelta()
			yaw -= mouseDelta.X * mouseSensitivity
			pitch -= mouseDelta.Y * mouseSensitivity

			if pitch > 1.5 {
				pitch = 1.5
			}
			if pitch < -1.5 {
				pitch = -1.5
			}
		}

		scroll := rl.GetMouseWheelMove()
		moveSpeed += scroll * 10
		if moveSpeed < 5 {
			moveSpeed = 5
		}

		forward := rl.NewVector3(
			float32(math.Cos(float64(pitch)))*float32(math.Sin(float64(yaw))),
			float32(math.Sin(float64(pitch))),
			float32(math.Cos(float64(pitch)))*float32(math.Cos(float64(yaw))),
		)
		right := rl.NewVector3(
			float32(math.Cos(float64(yaw))),
			0,
			float32(-math.Sin(float64(yaw))),
		)

		horizontalForward := rl.NewVector3(
			float32(math.Sin(float64(yaw))),
			0,
			float32(math.Cos(float64(yaw))),
		)

		// WASD movement, Space/Shift for vertical
		if rl.IsKeyDown(int32(rl.KeyW)) {
			camera.Position = rl.Vector3Add(camera.Position, rl.Vector3Scale(horizontalForward, moveSpeed*dt))
		}
		if rl.IsKeyDown(int32(rl.KeyS)) {
			camera.Position = rl.Vector3Subtract(camera.Position, rl.Vector3Scale(horizontalForward, moveSpeed*dt))
		}
		if rl.IsKeyDown(int32(rl.KeyD)) {
			camera.Position = rl.Vector3Subtract(camera.Position, rl.Vector3Scale(right, moveSpeed*dt))
		}
		if rl.IsKeyDown(int32(rl.KeyA)) {
			camera.Position = rl.Vector3Add(camera.Position, rl.Vector3Scale(right, moveSpeed*dt))
		}
		if rl.IsKeyDown(int32(rl.KeySpace)) {
			camera.Position.Y += moveSpeed * dt
		}
		if rl.IsKeyDown(int32(rl.KeyLeftShift)) {
			camera.Position.Y -= moveSpeed * dt
		}

		camera.Target = rl.Vector3Add(camera.Position, forward)

		resetAcceleration()
		updateGravity()
		updateAccelerationAndPosition(dt)

		trailTimer += dt
		if trailTimer >= trailInverval {
			trailTimer = 0
			for i := range objects {
				if i == 0 {
					continue
				}

				objects[i].Trail = append(objects[i].Trail, objects[i].Position)

				if len(objects[i].Trail) > maxTrailPoints {
					objects[i].Trail = objects[i].Trail[len(objects[i].Trail)-maxTrailPoints:]
				}
			}
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		rl.BeginMode3D(camera)
		rl.DrawGrid(500, 100)

		drawVectorArrows()

		for i := range objects {
			objects[i].draw()
		}

		rl.EndMode3D()

		for i := range objects {
			objects[i].DrawLabel(camera)
		}

		rl.DrawFPS(10, 10)
		drawDebugInfo(camera, moveSpeed, yaw, pitch, forward)
		rl.EndDrawing()
	}
}

func resetAcceleration() {
	// Reset Acceleration
	for i := range objects {
		objects[i].acceleration = rl.NewVector3(0, 0, 0)
	}
}

func updateGravity() {
	for i := range objects {
		for j := range objects {
			if i == j {
				continue
			}

			direction := rl.Vector3Subtract(objects[j].Position, objects[i].Position)
			distance := rl.Vector3Length(direction)

			if distance < 0.1 {
				continue
			}

			direction = rl.Vector3Normalize(direction)
			accelerationMagnitude := G * objects[j].Mass / (distance * distance)
			acceleration := rl.Vector3Scale(direction, accelerationMagnitude)
			objects[i].acceleration = rl.Vector3Add(objects[i].acceleration, acceleration)
		}
	}
}

func updateAccelerationAndPosition(dt float32) {
	for i := range objects {
		if i == 0 {
			continue
		}

		objects[i].velocity = rl.Vector3Add(
			objects[i].velocity,
			rl.Vector3Scale(objects[i].acceleration, dt),
		)

		objects[i].Position = rl.Vector3Add(
			objects[i].Position,
			rl.Vector3Scale(objects[i].velocity, dt),
		)
	}
}

func drawVectorArrows() {
	for i := range objects {
		if i == 0 {
			continue
		}

		trail := objects[i].Trail
		if len(trail) < 2 {
			continue
		}

		for j := 1; j < len(trail); j++ {
			alpha := float32(j) / float32(len(trail))
			color := rl.NewColor(
				objects[i].Color.R,
				objects[i].Color.G,
				objects[i].Color.B,
				uint8(alpha*200),
			)
			rl.DrawLine3D(trail[j-1], trail[j], color)
		}
	}
}

func drawDebugInfo(camera rl.Camera3D, moveSpeed float32, yaw float32, pitch float32, forward rl.Vector3) {
	debugY := int32(30)
	rl.DrawText(fmt.Sprintf("Position:  (%.2f, %.2f, %.2f)", camera.Position.X, camera.Position.Y, camera.Position.Z), 10, debugY, 20, rl.White)
	debugY += 20
	rl.DrawText(fmt.Sprintf("Direction: (%.2f, %.2f, %.2f)", forward.X, forward.Y, forward.Z), 10, debugY, 20, rl.White)
	debugY += 20
	rl.DrawText(fmt.Sprintf("Yaw: %.2f  Pitch: %.2f", yaw, pitch), 10, debugY, 20, rl.White)
	debugY += 20
	rl.DrawText(fmt.Sprintf("Speed: %.2f", moveSpeed), 10, debugY, 20, rl.White)
}
