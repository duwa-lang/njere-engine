package engine

import rl "github.com/gen2brain/raylib-go/raylib"

func (engine *Engine) load() {
	engine.Duwa.Call("init", nil)
}

func (engine *Engine) update() {
	// Check for F3 key to toggle debug window
	if rl.IsKeyPressed(rl.KeyF3) {
		engine.DebugWindow.Toggle()
	}

	engine.Duwa.Call("update", nil)
}

func (engine *Engine) draw() {
	rl.BeginDrawing()
	engine.Duwa.Call("draw", nil)

	// Draw debug window overlay after game rendering
	engine.DebugWindow.Draw(engine)

	rl.EndDrawing()
}