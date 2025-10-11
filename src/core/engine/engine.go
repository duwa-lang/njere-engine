package engine

import (
	"github.com/duwa-lang/duwa/src/duwa"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var Njere *Engine

type Engine struct {
	Title  string
	Width  int32
	Height int32

	Duwa        *duwa.Duwa
	DebugWindow *DebugWindow
}

func New(title string) (engine *Engine) {
	Njere = new(Engine)

	Njere.Title = title
	Njere.Width = 800
	Njere.Height = 600
	Njere.DebugWindow = NewDebugWindow()

	rl.InitWindow(800, 450, title)
	rl.SetTargetFPS(60)

	return Njere
}

func (engine *Engine) Run() {
	engine.load()

	for !rl.WindowShouldClose() {
		engine.update()
		engine.draw()
	}
}

func (engine *Engine) Quit() {
	rl.CloseWindow()
}

func (engine *Engine) SetTitle(value string) {
	engine.Title = string(value)
	rl.SetWindowTitle(value)
}
