package main

import rl "github.com/gen2brain/raylib-go/raylib"

// ---------------------------------------------------------------------------
// Unit system derived from the original setup:
//   G = 6, Sun mass = 1000
//   1 AU = 20 sim units  (Earth orbit radius)
//   Circular orbit velocity: v = sqrt(G * M_sun / r) = sqrt(6000 / r)
//
// Positions  — semi-major axis (AU) * 20
// Masses     — relative to Earth (Earth = 1), matching real ratios
// Radii      — inner planets scaled from Earth (0.6) by real km ratio;
//              gas giants compressed into [1.0, 1.8] to stay visible
//              without drowning the inner system
// Velocities — circular orbit speed on the +Z axis (starting on +X axis)
// --------------------------------------------------------------------------

var (
	sun = Object{
		Name:     "Sun",
		Position: rl.NewVector3(0, 0, 0),
		Radius:   2.5,
		Mass:     1000,
		velocity: rl.NewVector3(0, 0, 0),
		Color:    rl.Orange,
		Trail:    []rl.Vector3{},
	}

	// Mercury  | 0.387 AU | mass 0.055 Earth | v = sqrt(6000/7.74)  = 27.84
	mercury = Object{
		Name:     "Mercury",
		Position: rl.NewVector3(7.74, 0, 0),
		Radius:   0.15,
		Mass:     0.02,
		velocity: rl.NewVector3(0, 0, 27.40),
		Color:    rl.Gray,
		Trail:    []rl.Vector3{rl.NewVector3(7.74, 0, 0)},
	}

	// Venus    | 0.723 AU | mass 0.815 Earth | v = sqrt(6000/14.46) = 20.37
	venus = Object{
		Name:     "Venus",
		Position: rl.NewVector3(14.46, 0, 0),
		Radius:   0.57,
		Mass:     0.25,
		velocity: rl.NewVector3(0, 0, 20.05),
		Color:    rl.Yellow,
		Trail:    []rl.Vector3{rl.NewVector3(14.46, 0, 0)},
	}

	// Earth    | 1.0   AU | mass 1.0   Earth | v = sqrt(6000/20.0)  = 17.32
	earth = Object{
		Name:     "Earth",
		Position: rl.NewVector3(20.0, 0, 0),
		Radius:   0.6,
		Mass:     0.3,
		velocity: rl.NewVector3(0, 0, 17.05),
		Color:    rl.Green,
		Trail:    []rl.Vector3{rl.NewVector3(20.0, 0, 0)},
	}

	// Mars     | 1.524 AU | mass 0.107 Earth | v = sqrt(6000/30.48) = 14.03
	mars = Object{
		Name:     "Mars",
		Position: rl.NewVector3(30.48, 0, 0),
		Radius:   0.32,
		Mass:     0.03,
		velocity: rl.NewVector3(0, 0, 13.82),
		Color:    rl.Red,
		Trail:    []rl.Vector3{rl.NewVector3(30.48, 0, 0)},
	}

	// Jupiter  | 5.203 AU | mass 317.8 Earth | v = sqrt(6000/104.06) = 7.59
	jupiter = Object{
		Name:     "Jupiter",
		Position: rl.NewVector3(104.06, 0, 0),
		Radius:   1.8,
		Mass:     50,
		velocity: rl.NewVector3(0, 0, 7.59),
		Color:    rl.Orange,
		Trail:    []rl.Vector3{rl.NewVector3(104.06, 0, 0)},
	}

	// Saturn   | 9.537 AU | mass 95.2  Earth | v = sqrt(6000/190.74) = 5.61
	saturn = Object{
		Name:     "Saturn",
		Position: rl.NewVector3(190.74, 0, 0),
		Radius:   1.59,
		Mass:     30,
		velocity: rl.NewVector3(0, 0, 5.58),
		Color:    rl.NewColor(210, 180, 140, 255), // tan
		Trail:    []rl.Vector3{rl.NewVector3(190.74, 0, 0)},
	}

	// Uranus   | 19.19 AU | mass 14.5  Earth | v = sqrt(6000/383.8) = 3.95
	uranus = Object{
		Name:     "Uranus",
		Position: rl.NewVector3(383.8, 0, 0),
		Radius:   1.01,
		Mass:     10,
		velocity: rl.NewVector3(0, 0, 3.93),
		Color:    rl.SkyBlue,
		Trail:    []rl.Vector3{rl.NewVector3(383.8, 0, 0)},
	}

	// Neptune  | 30.07 AU | mass 17.1  Earth | v = sqrt(6000/601.4) = 3.16
	neptune = Object{
		Name:     "Neptune",
		Position: rl.NewVector3(601.4, 0, 0),
		Radius:   1.0,
		Mass:     10,
		velocity: rl.NewVector3(0, 0, 3.14),
		Color:    rl.Blue,
		Trail:    []rl.Vector3{rl.NewVector3(601.4, 0, 0)},
	}
)
