//go:build ebitenginevmguest

package main

import (
	"fmt"
	"strconv"

	"github.com/mechanical-lich/mlge/vmtest/guest"
	"github.com/mechanical-lich/mlge/vmtest/guest/minuitarget"
)

func init() { newHook = func(g *game) guest.Hook { return hook{g} } }

type hook struct{ g *game }

func (h hook) State() any {
	return map[string]any{"counter": h.g.counter, "picked": h.g.picked}
}

// Target names: ui:<element id> and row:<n> of the list.
func (h hook) Target(name string) (guest.Rect, bool) {
	var r guest.Router
	r.Handle("ui", func(id string) (guest.Rect, bool) { return minuitarget.ByID(h.g.gui, id) })
	r.Handle("row", func(n string) (guest.Rect, bool) {
		i, err := strconv.Atoi(n)
		if err != nil {
			return guest.Rect{}, false
		}
		return minuitarget.ListRow(h.g.list, i)
	})
	return r.Target(name)
}

func (h hook) Candidates() []string {
	names := []string{"ui:inc", "ui:count", "ui:fruit"}
	for i := range h.g.list.Items {
		names = append(names, fmt.Sprintf("row:%d", i))
	}
	return names
}

func (h hook) Debug(cmd string) (string, error) {
	switch cmd {
	case "quit":
		h.g.quit = true
		return "quitting", nil
	case "reset":
		h.g.counter = 0
		return "", nil
	}
	return "", fmt.Errorf("unknown debug command %q (quit, reset)", cmd)
}
