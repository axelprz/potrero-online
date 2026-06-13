package physics2d

import "math"

type Vector2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func Distance(a, b Vector2D) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return math.Sqrt(dx*dx + dy*dy)
}
