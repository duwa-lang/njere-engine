package modules

import (
	"fmt"

	"github.com/duwa-lang/duwa/src/object"
	"github.com/duwa-lang/duwa/src/token"
	"github.com/duwa-lang/duwa/src/values"
	"github.com/duwa-lang/njere/src/core/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
	rg "github.com/gen2brain/raylib-go/raygui"
	"github.com/shopspring/decimal"
)

// Helper to get integer from object
func getInt(obj object.Object) (int32, bool) {
	num, ok := obj.(*object.Integer)
	if !ok {
		return 0, false
	}
	val, _ := num.Value.Float64()
	return int32(val), true
}

// Helper to get float from object
func getFloat(obj object.Object) (float32, bool) {
	num, ok := obj.(*object.Integer)
	if !ok {
		return 0, false
	}
	val, _ := num.Value.Float64()
	return float32(val), true
}

// Window management
func methodSetTitle(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 1 {
		return object.NewError("wrong number of arguments. got=%d, want=1", len(args))
	}

	title, ok := args[0].(*object.String)
	if !ok {
		return object.NewError("argument to `title` must be a string, got %s", args[0].Type())
	}

	engine.Njere.SetTitle(title.Value)
	return nil
}

// Drawing functions
func methodClearBackground(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 3 {
		return object.NewError("wrong number of arguments. got=%d, want=3 (r, g, b)", len(args))
	}

	r, ok1 := getInt(args[0])
	g, ok2 := getInt(args[1])
	b, ok3 := getInt(args[2])

	if !ok1 || !ok2 || !ok3 {
		return object.NewError("arguments must be integers")
	}

	rl.ClearBackground(rl.NewColor(uint8(r), uint8(g), uint8(b), 255))
	return nil
}

func methodDrawRectangle(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 7 {
		return object.NewError("wrong number of arguments. got=%d, want=7 (x, y, width, height, r, g, b)", len(args))
	}

	x, ok1 := getInt(args[0])
	y, ok2 := getInt(args[1])
	width, ok3 := getInt(args[2])
	height, ok4 := getInt(args[3])
	r, ok5 := getInt(args[4])
	g, ok6 := getInt(args[5])
	b, ok7 := getInt(args[6])

	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 {
		return object.NewError("all arguments must be integers")
	}

	color := rl.NewColor(uint8(r), uint8(g), uint8(b), 255)
	rl.DrawRectangle(x, y, width, height, color)
	return nil
}

func methodDrawCircle(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 6 {
		return object.NewError("wrong number of arguments. got=%d, want=6 (x, y, radius, r, g, b)", len(args))
	}

	x, ok1 := getInt(args[0])
	y, ok2 := getInt(args[1])
	radius, ok3 := getFloat(args[2])
	r, ok4 := getInt(args[3])
	g, ok5 := getInt(args[4])
	b, ok6 := getInt(args[5])

	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
		return object.NewError("invalid argument types")
	}

	color := rl.NewColor(uint8(r), uint8(g), uint8(b), 255)
	rl.DrawCircle(x, y, radius, color)
	return nil
}

func methodDrawText(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 7 {
		return object.NewError("wrong number of arguments. got=%d, want=7 (text, x, y, size, r, g, b)", len(args))
	}

	text, ok := args[0].(*object.String)
	if !ok {
		return object.NewError("first argument must be a string")
	}

	x, ok1 := getInt(args[1])
	y, ok2 := getInt(args[2])
	size, ok3 := getInt(args[3])
	r, ok4 := getInt(args[4])
	g, ok5 := getInt(args[5])
	b, ok6 := getInt(args[6])

	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
		return object.NewError("numeric arguments must be integers")
	}

	color := rl.NewColor(uint8(r), uint8(g), uint8(b), 255)
	rl.DrawText(text.Value, x, y, size, color)
	return nil
}

// Input handling
func methodIsKeyPressed(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 1 {
		return object.NewError("wrong number of arguments. got=%d, want=1", len(args))
	}

	key, ok := getInt(args[0])
	if !ok {
		return object.NewError("argument must be an integer (key code)")
	}
	if rl.IsKeyDown(key) {
		return values.TRUE
	}
	return values.FALSE
}

func methodIsKeyDown(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 1 {
		return object.NewError("wrong number of arguments. got=%d, want=1", len(args))
	}

	key, ok := getInt(args[0])
	if !ok {
		return object.NewError("argument must be an integer (key code)")
	}

	if rl.IsKeyDown(key) {
		return values.TRUE
	}
	return values.FALSE
}

func methodIsMouseButtonPressed(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 1 {
		return object.NewError("wrong number of arguments. got=%d, want=1", len(args))
	}

	button, ok := getInt(args[0])
	if !ok {
		return object.NewError("argument must be an integer (button code)")
	}

	if rl.IsMouseButtonPressed(rl.MouseButton(button)) {
		return values.TRUE
	}
	return values.FALSE
}

// Collision detection
func methodCheckCollisionRecs(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 8 {
		return object.NewError("wrong number of arguments. got=%d, want=8 (x1, y1, w1, h1, x2, y2, w2, h2)", len(args))
	}

	x1, ok1 := getFloat(args[0])
	y1, ok2 := getFloat(args[1])
	w1, ok3 := getFloat(args[2])
	h1, ok4 := getFloat(args[3])
	x2, ok5 := getFloat(args[4])
	y2, ok6 := getFloat(args[5])
	w2, ok7 := getFloat(args[6])
	h2, ok8 := getFloat(args[7])

	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 || !ok8 {
		return object.NewError("all arguments must be numbers")
	}

	rec1 := rl.NewRectangle(x1, y1, w1, h1)
	rec2 := rl.NewRectangle(x2, y2, w2, h2)

	if rl.CheckCollisionRecs(rec1, rec2) {
		return values.TRUE
	}
	return values.FALSE
}

// Utility functions
func methodGetFrameTime(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 0 {
		return object.NewError("wrong number of arguments. got=%d, want=0", len(args))
	}

	return &object.Integer{Value: decimal.NewFromFloat(float64(rl.GetFrameTime()))}
}

func methodGetScreenWidth(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 0 {
		return object.NewError("wrong number of arguments. got=%d, want=0", len(args))
	}

	return &object.Integer{Value: decimal.NewFromInt(int64(rl.GetScreenWidth()))}
}

func methodGetScreenHeight(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 0 {
		return object.NewError("wrong number of arguments. got=%d, want=0", len(args))
	}

	return &object.Integer{Value: decimal.NewFromInt(int64(rl.GetScreenHeight()))}
}

// Debug/GUI functions using raygui
func methodGuiWindowBox(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 5 {
		return object.NewError("wrong number of arguments. got=%d, want=5 (x, y, width, height, title)", len(args))
	}

	x, ok1 := getFloat(args[0])
	y, ok2 := getFloat(args[1])
	width, ok3 := getFloat(args[2])
	height, ok4 := getFloat(args[3])
	title, ok5 := args[4].(*object.String)

	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return object.NewError("invalid argument types")
	}

	result := rg.WindowBox(rl.NewRectangle(x, y, width, height), title.Value)
	if result {
		return values.TRUE
	}
	return values.FALSE
}

func methodGuiLabel(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 5 {
		return object.NewError("wrong number of arguments. got=%d, want=5 (x, y, width, height, text)", len(args))
	}

	x, ok1 := getFloat(args[0])
	y, ok2 := getFloat(args[1])
	width, ok3 := getFloat(args[2])
	height, ok4 := getFloat(args[3])
	text, ok5 := args[4].(*object.String)

	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return object.NewError("invalid argument types")
	}

	rg.Label(rl.NewRectangle(x, y, width, height), text.Value)
	return nil
}

func methodGuiButton(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 5 {
		return object.NewError("wrong number of arguments. got=%d, want=5 (x, y, width, height, text)", len(args))
	}

	x, ok1 := getFloat(args[0])
	y, ok2 := getFloat(args[1])
	width, ok3 := getFloat(args[2])
	height, ok4 := getFloat(args[3])
	text, ok5 := args[4].(*object.String)

	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return object.NewError("invalid argument types")
	}

	result := rg.Button(rl.NewRectangle(x, y, width, height), text.Value)
	if result {
		return values.TRUE
	}
	return values.FALSE
}

func methodGuiValueBox(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 6 {
		return object.NewError("wrong number of arguments. got=%d, want=6 (x, y, width, height, text, value)", len(args))
	}

	x, ok1 := getFloat(args[0])
	y, ok2 := getFloat(args[1])
	width, ok3 := getFloat(args[2])
	height, ok4 := getFloat(args[3])
	text, ok5 := args[4].(*object.String)
	value, ok6 := getInt(args[5])

	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
		return object.NewError("invalid argument types")
	}

	displayText := fmt.Sprintf("%s: %d", text.Value, value)
	rg.Label(rl.NewRectangle(x, y, width, height), displayText)
	return nil
}

func methodGetFPS(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 0 {
		return object.NewError("wrong number of arguments. got=%d, want=0", len(args))
	}

	return &object.Integer{Value: decimal.NewFromInt(int64(rl.GetFPS()))}
}

// Environment inspection functions
func methodGetEnvVar(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 1 {
		return object.NewError("wrong number of arguments. got=%d, want=1 (variable name)", len(args))
	}

	varName, ok := args[0].(*object.String)
	if !ok {
		return object.NewError("argument must be a string (variable name)")
	}

	if val, exists := engine.Njere.Duwa.Environment.Get(varName.Value); exists {
		return val
	}

	return values.NULL
}

func methodGetAllEnvVars(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 0 {
		return object.NewError("wrong number of arguments. got=%d, want=0", len(args))
	}

	envVars := engine.Njere.Duwa.Environment.All()

	// Convert to Duwa array
	elements := make([]object.Object, 0, len(envVars))
	for name := range envVars {
		elements = append(elements, &object.String{Value: name})
	}

	return &object.Array{Elements: elements}
}

func methodEnvVarExists(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 1 {
		return object.NewError("wrong number of arguments. got=%d, want=1 (variable name)", len(args))
	}

	varName, ok := args[0].(*object.String)
	if !ok {
		return object.NewError("argument must be a string (variable name)")
	}

	if engine.Njere.Duwa.Environment.Has(varName.Value) {
		return values.TRUE
	}
	return values.FALSE
}

func Module() *object.LibraryModule {
	methods := map[string]*object.LibraryFunction{
		// Window
		"setTitle": object.NewBuiltin("setTitle", methodSetTitle),

		// Drawing
		"clearBackground":  object.NewBuiltin("clearBackground", methodClearBackground),
		"drawRectangle":    object.NewBuiltin("drawRectangle", methodDrawRectangle),
		"drawCircle":       object.NewBuiltin("drawCircle", methodDrawCircle),
		"drawText":         object.NewBuiltin("drawText", methodDrawText),

		// Input
		"isKeyPressed":          object.NewBuiltin("isKeyPressed", methodIsKeyPressed),
		"isKeyDown":             object.NewBuiltin("isKeyDown", methodIsKeyDown),
		"isMouseButtonPressed":  object.NewBuiltin("isMouseButtonPressed", methodIsMouseButtonPressed),

		// Collision
		"checkCollisionRecs": object.NewBuiltin("checkCollisionRecs", methodCheckCollisionRecs),

		// Utility
		"getFrameTime":     object.NewBuiltin("getFrameTime", methodGetFrameTime),
		"getScreenWidth":   object.NewBuiltin("getScreenWidth", methodGetScreenWidth),
		"getScreenHeight":  object.NewBuiltin("getScreenHeight", methodGetScreenHeight),
		"getFPS":           object.NewBuiltin("getFPS", methodGetFPS),

		// GUI/Debug (raygui)
		"guiWindowBox": object.NewBuiltin("guiWindowBox", methodGuiWindowBox),
		"guiLabel":     object.NewBuiltin("guiLabel", methodGuiLabel),
		"guiButton":    object.NewBuiltin("guiButton", methodGuiButton),
		"guiValueBox":  object.NewBuiltin("guiValueBox", methodGuiValueBox),
	}

	properties := map[string]object.Object{
		"KEY_SPACE":         &object.Integer{Value: decimal.NewFromInt(int64(rl.KeySpace))},
		"MOUSE_BUTTON_LEFT": &object.Integer{Value: decimal.NewFromInt(int64(rl.MouseLeftButton))},
	}

	return object.NewBuiltInLibraryModuleWithProperties("zenera", methods, properties)
}
