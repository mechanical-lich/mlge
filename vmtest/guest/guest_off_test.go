//go:build !ebitenginevmguest

package guest

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

type plainGame struct{}

func (plainGame) Update() error              { return nil }
func (plainGame) Draw(*ebiten.Image)         {}
func (plainGame) Layout(w, h int) (int, int) { return w, h }

func TestWrapIsIdentityWithoutTag(t *testing.T) {
	g := &plainGame{}
	if got := Wrap(g, nil); got != ebiten.Game(g) {
		t.Errorf("Wrap = %T, want the game itself", got)
	}
	if Start(nil) {
		t.Error("Start reported a sidecar")
	}
	Lock()()
}
