//go:build !ebitenginevmguest

package guest

import "github.com/hajimehoshi/ebiten/v2"

// Wrap returns g unchanged: this build has no sidecar.
func Wrap(g ebiten.Game, h Hook) ebiten.Game { return g }

// Start does nothing in this build and reports false.
func Start(h Hook) bool { return false }

// Lock is a no-op in this build.
func Lock() func() { return noop }

func noop() {}
