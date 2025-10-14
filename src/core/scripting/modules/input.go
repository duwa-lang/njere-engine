package modules

import (
	"github.com/duwa-lang/duwa/src/object"
	"github.com/duwa-lang/duwa/src/token"
	"github.com/duwa-lang/duwa/src/values"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/shopspring/decimal"
)

// Input handling
func methodIsKeyPressed(env *object.Environment, tok token.Token, args ...object.Object) object.Object {
	if len(args) != 1 {
		return object.NewError("wrong number of arguments. got=%d, want=1", len(args))
	}

	key, ok := getInt(args[0])
	if !ok {
		return object.NewError("argument must be an integer (key code)")
	}

	if rl.IsKeyPressed(key) {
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

func InputModule() *object.LibraryModule {
	methods := map[string]*object.LibraryFunction{
		"isKeyPressed":         object.NewBuiltin("isKeyPressed", methodIsKeyPressed),
		"isKeyDown":            object.NewBuiltin("isKeyDown", methodIsKeyDown),
		"isMouseButtonPressed": object.NewBuiltin("isMouseButtonPressed", methodIsMouseButtonPressed),
	}

	properties := map[string]object.Object{
		"KEY_SPACE":         &object.Integer{Value: decimal.NewFromInt(int64(rl.KeySpace))},
		"MOUSE_BUTTON_LEFT": &object.Integer{Value: decimal.NewFromInt(int64(rl.MouseLeftButton))},
	}

	return object.NewBuiltInLibraryModuleWithProperties("zolowetsa", methods, properties)
}
