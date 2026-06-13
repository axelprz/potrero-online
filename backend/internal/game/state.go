package game

import (
	"math"

	"potrero-online-backend/pkg/physics2d" // Ajusta a tu módulo
)

type PlayerInput struct {
	Up    bool `json:"up"`
	Down  bool `json:"down"`
	Left  bool `json:"left"`
	Right bool `json:"right"`
	Kick  bool `json:"kick"`
}

type Player struct {
	ID       string             `json:"id"`
	Position physics2d.Vector2D `json:"position"`
	Velocity physics2d.Vector2D `json:"velocity"`
	Radius   float64            `json:"radius"`
	Inputs   PlayerInput        `json:"-"`
}

type Ball struct {
	Position physics2d.Vector2D `json:"position"`
	Velocity physics2d.Vector2D `json:"velocity"`
	Radius   float64            `json:"radius"`
}

type GameState struct {
	Players map[string]*Player `json:"players"`
	Ball    Ball               `json:"ball"`
	Score   map[string]int     `json:"score"`

	// NUEVO: Máquina de Estados
	Status string `json:"status"` // "PLAYING" o "GOAL"
	Timer  int    `json:"timer"`  // Reloj de cuenta regresiva por Ticks (60 Ticks = 1 seg)
}

func NewGameState() *GameState {
	return &GameState{
		Players: make(map[string]*Player),
		Ball: Ball{
			Position: physics2d.Vector2D{X: 500, Y: 250},
			Velocity: physics2d.Vector2D{X: 0, Y: 0},
			Radius:   10,
		},
		Score:  map[string]int{"rojo": 0, "azul": 0},
		Status: "PLAYING",
		Timer:  0,
	}
}

func (g *GameState) Update() {
	const playerSpeed = 3.2
	const canvasWidth = 1000.0
	const canvasHeight = 500.0

	// AJUSTE DE FÍSICAS: Fricción más suave (rueda más)
	const ballFriction = 0.985
	const goalTopY = 150.0
	const goalBottomY = 350.0
	const netDepth = 40.0 // La profundidad de nuestra red

	// 1. MANEJO DE ESTADOS (Cuenta regresiva del gol)
	if g.Status == "GOAL" {
		g.Timer--
		if g.Timer <= 0 {
			g.ResetPositions()
			g.Status = "PLAYING"
		}
		// Nota: No usamos 'return' aquí porque queremos que las físicas (jugadores y pelota)
		// sigan funcionando durante la celebración (5 segundos).
	}

	// 2. ACTUALIZAR JUGADORES
	for _, p := range g.Players {
		p.Velocity.X = 0
		p.Velocity.Y = 0

		if p.Inputs.Up {
			p.Velocity.Y -= playerSpeed
		}
		if p.Inputs.Down {
			p.Velocity.Y += playerSpeed
		}
		if p.Inputs.Left {
			p.Velocity.X -= playerSpeed
		}
		if p.Inputs.Right {
			p.Velocity.X += playerSpeed
		}

		p.Position.X += p.Velocity.X
		p.Position.Y += p.Velocity.Y

		// Límites del Jugador (Nunca entran al arco)
		if p.Position.X < p.Radius {
			p.Position.X = p.Radius
		}
		if p.Position.X > canvasWidth-p.Radius {
			p.Position.X = canvasWidth - p.Radius
		}
		if p.Position.Y < p.Radius {
			p.Position.Y = p.Radius
		}
		if p.Position.Y > canvasHeight-p.Radius {
			p.Position.Y = canvasHeight - p.Radius
		}

		// COLISIONES JUGADOR VS PELOTA
		dist := physics2d.Distance(p.Position, g.Ball.Position)
		minDist := p.Radius + g.Ball.Radius
		kickReach := minDist + 8.0

		if p.Inputs.Kick && dist < kickReach {
			nx := (g.Ball.Position.X - p.Position.X) / dist
			ny := (g.Ball.Position.Y - p.Position.Y) / dist

			// AJUSTE DE FÍSICAS: Tiro mucho más potente
			kickForce := 16.0
			g.Ball.Velocity.X = nx * kickForce
			g.Ball.Velocity.Y = ny * kickForce

		} else if dist < minDist {
			overlap := minDist - dist
			nx := (g.Ball.Position.X - p.Position.X) / dist
			ny := (g.Ball.Position.Y - p.Position.Y) / dist

			g.Ball.Position.X += nx * overlap
			g.Ball.Position.Y += ny * overlap

			pushForce := 1.2
			g.Ball.Velocity.X += nx * pushForce
			g.Ball.Velocity.Y += ny * pushForce
		}
	}

	// 3. ACTUALIZAR LA PELOTA
	g.Ball.Velocity.X *= ballFriction
	g.Ball.Velocity.Y *= ballFriction

	if math.Abs(g.Ball.Velocity.X) < 0.05 {
		g.Ball.Velocity.X = 0
	}
	if math.Abs(g.Ball.Velocity.Y) < 0.05 {
		g.Ball.Velocity.Y = 0
	}

	g.Ball.Position.X += g.Ball.Velocity.X
	g.Ball.Position.Y += g.Ball.Velocity.Y

	// 4. LÓGICA DE LOS ARCOS Y LA RED (Profundidad matemática)

	// Lado Izquierdo
	if g.Ball.Position.X < g.Ball.Radius {
		if g.Ball.Position.Y > goalTopY && g.Ball.Position.Y < goalBottomY {
			// ¡ENTRÓ AL ARCO! Disparamos el estado de Gol si estábamos jugando
			if g.Status == "PLAYING" {
				g.Status = "GOAL"
				g.Timer = 60 * 2 // 60 Ticks * 5 segundos = 300 Ticks
				g.Score["rojo"]++
			}

			// Físicas dentro de la Red (Permitimos que avance hasta -40)
			if g.Ball.Position.X < -netDepth+g.Ball.Radius {
				g.Ball.Position.X = -netDepth + g.Ball.Radius
				g.Ball.Velocity.X *= -0.3 // Rebote "muerto" en el fondo de la red
			}
		} else {
			// Chocó con la pared afuera del arco
			g.Ball.Position.X = g.Ball.Radius
			g.Ball.Velocity.X *= -0.8
		}
	}

	// Lado Derecho
	if g.Ball.Position.X > canvasWidth-g.Ball.Radius {
		if g.Ball.Position.Y > goalTopY && g.Ball.Position.Y < goalBottomY {
			// ¡ENTRÓ AL ARCO DERECHO!
			if g.Status == "PLAYING" {
				g.Status = "GOAL"
				g.Timer = 60 * 2
				g.Score["azul"]++
			}

			// Físicas dentro de la Red (Avanza hasta 1040)
			if g.Ball.Position.X > canvasWidth+netDepth-g.Ball.Radius {
				g.Ball.Position.X = canvasWidth + netDepth - g.Ball.Radius
				g.Ball.Velocity.X *= -0.3
			}
		} else {
			g.Ball.Position.X = canvasWidth - g.Ball.Radius
			g.Ball.Velocity.X *= -0.8
		}
	}

	// Rebotes Superior e Inferior
	if g.Ball.Position.Y < g.Ball.Radius {
		g.Ball.Position.Y = g.Ball.Radius
		g.Ball.Velocity.Y *= -0.8
	} else if g.Ball.Position.Y > canvasHeight-g.Ball.Radius {
		g.Ball.Position.Y = canvasHeight - g.Ball.Radius
		g.Ball.Velocity.Y *= -0.8
	}
}

func (g *GameState) ResetPositions() {
	g.Ball.Position.X = 500
	g.Ball.Position.Y = 250
	g.Ball.Velocity.X = 0
	g.Ball.Velocity.Y = 0

	for _, p := range g.Players {
		p.Position.X = 400
		p.Position.Y = 250
		p.Velocity.X = 0
		p.Velocity.Y = 0
	}
}
