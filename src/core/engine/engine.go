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

	return Njere
}

func (engine *Engine) Run() {
	engine.load()

	// Initialize window after init() is called (so script can set size)
	rl.InitWindow(engine.Width, engine.Height, engine.Title)
	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {
		engine.update()
		engine.draw()
	}
}

func (engine *Engine) SetSize(width, height int32) {
	engine.Width = width
	engine.Height = height
}

func (engine *Engine) Quit() {
	rl.CloseWindow()
}

func (engine *Engine) SetTitle(value string) {
	engine.Title = value
	// Only set window title if window is already initialized
	if rl.IsWindowReady() {
		rl.SetWindowTitle(value)
	}
}
