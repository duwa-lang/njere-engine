package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/duwa-lang/duwa/src/duwa"
	"github.com/duwa-lang/duwa/src/object"
	"github.com/duwa-lang/duwa/src/runtime"
	"github.com/duwa-lang/duwa/src/runtime/native"
	"github.com/duwa-lang/njere-engine/src/core/engine"
	"github.com/duwa-lang/njere-engine/src/core/scripting/modules"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	console := native.NewConsole()

	env := object.New(logger, console)
	if false {
		debugObserver := runtime.NewDebuggerObserver(logger, false)
		env.ObserverManager.Register(debugObserver)
	}

	duwa := duwa.New(env)

	modules.Register()

	njere := engine.New("Sample engine")
	defer njere.Quit()
	njere.Duwa = duwa

	value := duwa.RunFile("./examples/flappy.duwa")
	if value != nil {
		if object.IsError(value) {
			log.Fatal(value.String())
		}
	}

	njere.Run()
}
