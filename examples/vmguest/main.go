// Command vmguest is the smallest game vmtest can drive: one button, a
// counter, a list box. It is the engine's own end-to-end test (vmtest's
// e2e_test.go) and a template for a game's hook (vmhook.go).
//
//	cd examples/vmguest && go run ../../cmd/vmtest run smoke
package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/mlge/ui/minui"
	"github.com/mechanical-lich/mlge/vmtest/guest"
)

const screenW, screenH = 320, 240

type game struct {
	gui     *minui.GUI
	label   *minui.Label
	list    *minui.ListBox
	counter int
	picked  string
	quit    bool
}

func newGame() *game {
	g := &game{gui: minui.NewGUI()}
	root := minui.NewPanel("root")
	root.SetBounds(minui.Rect{X: 0, Y: 0, Width: screenW, Height: screenH})

	btn := minui.NewButton("inc", "Add one")
	btn.SetBounds(minui.Rect{X: 20, Y: 20, Width: 120, Height: 30})
	btn.OnClick = func() {
		g.counter++
		g.label.Text = fmt.Sprintf("Count: %d", g.counter)
	}
	root.AddChild(btn)

	g.label = minui.NewLabel("count", "Count: 0")
	g.label.SetBounds(minui.Rect{X: 160, Y: 26, Width: 140, Height: 20})
	root.AddChild(g.label)

	g.list = minui.NewListBox("fruit", []string{"Apple", "Banana", "Cherry", "Damson", "Elderberry", "Fig", "Grape", "Huckleberry"})
	g.list.SetBounds(minui.Rect{X: 20, Y: 70, Width: 200, Height: 100})
	g.list.OnSelect = func(_ int, item string) { g.picked = item }
	root.AddChild(g.list)

	g.gui.AddElement(root)
	return g
}

func (g *game) Update() error {
	if g.quit {
		return ebiten.Termination
	}
	g.gui.Update()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{30, 30, 40, 255})
	g.gui.Layout()
	g.gui.Draw(screen)
}

func (g *game) Layout(int, int) (int, int) { return screenW, screenH }

// newHook is set by vmhook.go in guest builds.
var newHook func(*game) guest.Hook

func main() {
	ebiten.SetWindowSize(screenW*2, screenH*2)
	ebiten.SetWindowTitle("vmguest")
	g := newGame()
	var h guest.Hook
	if newHook != nil {
		h = newHook(g)
	}
	if err := ebiten.RunGame(guest.Wrap(g, h)); err != nil {
		log.Fatal(err)
	}
}
