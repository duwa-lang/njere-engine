package modules

import (
	"github.com/duwa-lang/duwa/src/object"
	"github.com/duwa-lang/duwa/src/token"
	"github.com/duwa-lang/duwa/src/values"
	rl "github.com/gen2brain/raylib-go/raylib"
)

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

func GraphicsModule() *object.LibraryModule {
	methods := map[string]*object.LibraryFunction{
		// Drawing
		"clearBackground":  object.NewBuiltin("clearBackground", methodClearBackground),
		"drawRectangle":    object.NewBuiltin("drawRectangle", methodDrawRectangle),
		"drawCircle":       object.NewBuiltin("drawCircle", methodDrawCircle),
		"drawText":         object.NewBuiltin("drawText", methodDrawText),

		// Collision
		"checkCollisionRecs": object.NewBuiltin("checkCollisionRecs", methodCheckCollisionRecs),
	}

	return object.NewBuiltInLibraryModule("zojambula", methods)
}
