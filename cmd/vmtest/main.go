// Command vmtest plays JSON-lines scripts against a game running as an
// Ebitengine VM guest. Add it to the game's module as a tool and run it from
// there, so the host is built against the game's Ebiten:
//
//	go get -tool github.com/mechanical-lich/mlge/cmd/vmtest
//	go tool vmtest run new_game
//
// See docs/vmtest.md in mlge.
package main

import (
	"os"

	"github.com/mechanical-lich/mlge/vmtest"
)

func main() { os.Exit(vmtest.Main(os.Args[1:])) }
