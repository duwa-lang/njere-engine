package modules

import "github.com/duwa-lang/duwa/src/modules"

func Register() {
	modules.RegisterModule("zenera", Module())
}
