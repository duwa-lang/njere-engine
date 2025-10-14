package modules

import (
	"fmt"

	"github.com/duwa-lang/duwa/src/object"
	"github.com/duwa-lang/duwa/src/token"
	"github.com/duwa-lang/duwa/src/values"
	rl "github.com/gen2brain/raylib-go/raylib"
	rg "github.com/gen2brain/raylib-go/raygui"
)

// GUI/Debug functions using raygui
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

func GuiModule() *object.LibraryModule {
	methods := map[string]*object.LibraryFunction{
		"windowBox": object.NewBuiltin("windowBox", methodGuiWindowBox),
		"label":     object.NewBuiltin("label", methodGuiLabel),
		"button":    object.NewBuiltin("button", methodGuiButton),
		"valueBox":  object.NewBuiltin("valueBox", methodGuiValueBox),
	}

	return object.NewBuiltInLibraryModule("gui", methods)
}
