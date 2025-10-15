package modules

import (
	"github.com/duwa-lang/duwa/src/object"
	"github.com/duwa-lang/duwa/src/token"
	"github.com/duwa-lang/njere-engine/src/core/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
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

func methodSetSize(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 2 {
		return object.NewError("wrong number of arguments. got=%d, want=2 (width, height)", len(args))
	}

	width, ok1 := getInt(args[0])
	height, ok2 := getInt(args[1])

	if !ok1 || !ok2 {
		return object.NewError("arguments must be integers")
	}

	engine.Njere.SetSize(width, height)
	return nil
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

func methodGetFPS(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 0 {
		return object.NewError("wrong number of arguments. got=%d, want=0", len(args))
	}

	return &object.Integer{Value: decimal.NewFromInt(int64(rl.GetFPS()))}
}

func WindowModule() *object.LibraryModule {
	methods := map[string]*object.LibraryFunction{
		// Window
		"setTitle": object.NewBuiltin("setTitle", methodSetTitle),
		"setSize":  object.NewBuiltin("setSize", methodSetSize),

		// Utility
		"getFrameTime":    object.NewBuiltin("getFrameTime", methodGetFrameTime),
		"getScreenWidth":  object.NewBuiltin("getScreenWidth", methodGetScreenWidth),
		"getScreenHeight": object.NewBuiltin("getScreenHeight", methodGetScreenHeight),
		"getFPS":          object.NewBuiltin("getFPS", methodGetFPS),
	}

	return object.NewBuiltInLibraryModule("zenera", methods)
}
