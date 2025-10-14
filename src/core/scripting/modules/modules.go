package modules

import "github.com/duwa-lang/duwa/src/modules"

func Register() {
	// Register each module separately with its own name
	modules.RegisterModule("zenera", WindowModule())       // Window management
	modules.RegisterModule("zojambula", GraphicsModule())  // Drawing/Graphics
	modules.RegisterModule("zolowetsa", InputModule())     // Input handling
	modules.RegisterModule("gui", GuiModule())             // GUI/Debug
}
