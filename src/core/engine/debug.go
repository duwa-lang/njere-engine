package engine

import (
	"fmt"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
	rg "github.com/gen2brain/raylib-go/raygui"
)

type DebugWindow struct {
	Enabled      bool
	X            float32
	Y            float32
	Width        float32
	Height       float32
	ScrollOffset rl.Vector2
	ContentHeight float32
}

func NewDebugWindow() *DebugWindow {
	return &DebugWindow{
		Enabled:       false,
		X:             10,
		Y:             10,
		Width:         300,
		Height:        400,
		ScrollOffset:  rl.NewVector2(0, 0),
		ContentHeight: 0,
	}
}

func (dw *DebugWindow) Toggle() {
	dw.Enabled = !dw.Enabled
}

func (dw *DebugWindow) Draw(engine *Engine) {
	if !dw.Enabled {
		return
	}

	// Draw window box
	rg.WindowBox(rl.NewRectangle(dw.X, dw.Y, dw.Width, dw.Height), "Debug - Environment Variables")

	// Get all environment variables
	envVars := engine.Duwa.Environment.All()

	// Sort variable names for consistent display
	varNames := make([]string, 0, len(envVars))
	for name := range envVars {
		varNames = append(varNames, name)
	}
	sort.Strings(varNames)

	// Calculate content size
	lineHeight := float32(20)
	headerHeight := float32(60) // FPS + separator
	contentStartY := dw.Y + 30

	// Calculate total content height (FPS + separator + all variables + hint)
	totalVarHeight := float32(len(varNames)) * lineHeight
	dw.ContentHeight = headerHeight + totalVarHeight + 30 // +30 for hint at bottom

	// Define scroll panel area (below window title bar, above bottom hint)
	panelBounds := rl.NewRectangle(dw.X+5, contentStartY, dw.Width-10, dw.Height-40)
	contentBounds := rl.NewRectangle(0, 0, dw.Width-30, dw.ContentHeight)

	// Create view rectangle for the scroll panel
	view := panelBounds

	// Draw scroll panel
	rg.ScrollPanel(panelBounds, "", contentBounds, &dw.ScrollOffset, &view)

	// Begin scissor mode for clipping (use view for the clipped area)
	rl.BeginScissorMode(int32(view.X), int32(view.Y), int32(view.Width), int32(view.Height))

	// Calculate drawing position with scroll offset
	yPos := contentStartY - dw.ScrollOffset.Y

	// Add FPS at the top
	fpsText := fmt.Sprintf("FPS: %d", rl.GetFPS())
	rl.DrawText(fpsText, int32(dw.X+10), int32(yPos), 16, rl.Lime)
	yPos += lineHeight + 5

	// Draw a separator
	rl.DrawLine(int32(dw.X+10), int32(yPos), int32(dw.X+dw.Width-30), int32(yPos), rl.Black)
	yPos += 10

	// Display each variable
	for _, name := range varNames {
		value := envVars[name]
		valueStr := value.String()

		// Truncate long values
		if len(valueStr) > 25 {
			valueStr = valueStr[:22] + "..."
		}

		text := fmt.Sprintf("%s: %s", name, valueStr)
		rl.DrawText(text, int32(dw.X+10), int32(yPos), 14, rl.Black)

		yPos += lineHeight
	}

	// End scissor mode
	rl.EndScissorMode()

	// Draw toggle hint at bottom (outside scroll area)
	hintY := dw.Y + dw.Height - 20
	rl.DrawText("Press F3 to toggle", int32(dw.X+10), int32(hintY), 12, rl.Black)
}
